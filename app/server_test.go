package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRemoteTCPAndHTTP(t *testing.T) {
	e := NewEngine(DefaultSettings())
	r := NewRemote(e)
	r.Start(16100, 18181, []byte("<html>web view</html>"), nil)
	if r.TCPError != "" || r.HTTPError != "" {
		t.Fatalf("listen: %s %s", r.TCPError, r.HTTPError)
	}
	c, err := net.Dial("tcp", "127.0.0.1:16100")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	rd := bufio.NewReader(c)
	first, _ := rd.ReadString('\n')
	if !strings.HasPrefix(first, "STATE {") {
		t.Fatalf("greeting %q", first)
	}
	c.Write([]byte("SET 00:10:00\r\nPRESET 2\nbogus\n"))
	var replies []string
	deadline := time.Now().Add(3 * time.Second)
	for len(replies) < 3 && time.Now().Before(deadline) {
		c.SetReadDeadline(deadline)
		l, err := rd.ReadString('\n')
		if err != nil {
			break
		}
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "STATE ") {
			replies = append(replies, l)
		}
	}
	if len(replies) != 3 || replies[0] != "OK" || replies[1] != "OK" || !strings.HasPrefix(replies[2], "ERR unknown") {
		t.Fatalf("replies %q", replies)
	}
	// A pushed state should show preset 2 (10:00).
	var st map[string]any
	for time.Now().Before(deadline) {
		l, err := rd.ReadString('\n')
		if err != nil {
			break
		}
		if strings.HasPrefix(l, "STATE ") {
			json.Unmarshal([]byte(strings.TrimPrefix(strings.TrimSpace(l), "STATE ")), &st)
			if st["preset"] == float64(2) {
				break
			}
		}
	}
	if st["remaining"] != "00:10:00" {
		t.Fatalf("pushed state %v", st)
	}

	get := func(path string) (int, string) {
		resp, err := http.Get("http://127.0.0.1:18181" + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if code, body := get("/api/msg?text=HELLO%20STAGE"); code != 200 || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("msg: %d %s", code, body)
	}
	if code, _ := get("/api/jog/+60"); code != 200 {
		t.Fatal("jog")
	}
	if code, _ := get("/api/cmd?c=START"); code != 200 {
		t.Fatal("start")
	}
	code, body := get("/api/state")
	if code != 200 || !strings.Contains(body, `"message":"HELLO STAGE"`) || !strings.Contains(body, `"state":"RUNNING"`) || !strings.Contains(body, `"durationSec":600`) {
		t.Fatalf("state: %s", body)
	}
	if code, _ := get("/api/nope"); code != 400 {
		t.Fatal("unknown verb should be 400")
	}
	if _, body := get("/"); body != "<html>web view</html>" {
		t.Fatal("web view")
	}
}
