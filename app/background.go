package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The output background picture is kept as one file next to the settings
// ("NL Event Timer background.jpg" or ".png"). The settings only hold a short
// token that changes whenever the picture changes, so screens know when to
// fetch it again.

const bgMaxBytes = 25 << 20 // 25 MB is far more than a 4K JPEG needs

var (
	bgMu        sync.Mutex
	bgCacheTok  string
	bgCacheData string
)

func (st *Store) bgPath(ext string) string {
	dir := filepath.Dir(st.path)
	if filepath.Base(st.path) == "settings.json" { // the %APPDATA% layout
		return filepath.Join(dir, "background"+ext)
	}
	return filepath.Join(dir, "NL Event Timer background"+ext)
}

// SaveBackground stores a picture given as a data URL (what a browser file
// picker produces) and returns its token.
func (st *Store) SaveBackground(dataURL string) (string, error) {
	head, b64, ok := strings.Cut(dataURL, ",")
	if !ok || !strings.HasPrefix(head, "data:") || !strings.HasSuffix(head, ";base64") {
		return "", fmt.Errorf("not a picture")
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", fmt.Errorf("damaged picture data")
	}
	if len(raw) > bgMaxBytes {
		return "", fmt.Errorf("picture is too large (max 25 MB)")
	}
	var ext string
	switch {
	case bytes.HasPrefix(raw, []byte{0xFF, 0xD8, 0xFF}):
		ext = ".jpg"
	case bytes.HasPrefix(raw, []byte("\x89PNG\r\n\x1a\n")):
		ext = ".png"
	default:
		return "", fmt.Errorf("only JPG and PNG pictures can be used")
	}
	if err := writeFileAtomic(st.bgPath(ext), raw); err != nil {
		return "", err
	}
	other := ".png"
	if ext == ".png" {
		other = ".jpg"
	}
	_ = os.Remove(st.bgPath(other))
	sum := sha1.Sum(raw)
	return hex.EncodeToString(sum[:6]) + ext, nil
}

// ClearBackground removes the picture file.
func (st *Store) ClearBackground() {
	_ = os.Remove(st.bgPath(".jpg"))
	_ = os.Remove(st.bgPath(".png"))
}

// BackgroundFile returns the picture's bytes and content type for a token.
func (st *Store) BackgroundFile(token string) ([]byte, string, bool) {
	if token == "" {
		return nil, "", false
	}
	ext := filepath.Ext(token)
	if ext != ".jpg" && ext != ".png" {
		return nil, "", false
	}
	b, err := os.ReadFile(st.bgPath(ext))
	if err != nil || len(b) == 0 {
		return nil, "", false
	}
	ct := "image/jpeg"
	if ext == ".png" {
		ct = "image/png"
	}
	return b, ct, true
}

// BackgroundDataURL returns the picture for a token as a data URL, or "" if
// there is none. The last one is cached.
func (st *Store) BackgroundDataURL(token string) string {
	bgMu.Lock()
	defer bgMu.Unlock()
	if token == bgCacheTok && bgCacheData != "" {
		return bgCacheData
	}
	b, ct, ok := st.BackgroundFile(token)
	if !ok {
		return ""
	}
	bgCacheTok, bgCacheData = token, "data:"+ct+";base64,"+base64.StdEncoding.EncodeToString(b)
	return bgCacheData
}

// SetBackground saves a new picture (or removes it when dataURL is empty)
// and records it in the settings.
func SetBackground(e *Engine, st *Store, dataURL string) error {
	if dataURL == "" {
		st.ClearBackground()
		e.UpdateSettings(func(s *Settings) { s.BgImage = "" })
		return nil
	}
	tok, err := st.SaveBackground(dataURL)
	if err != nil {
		return err
	}
	e.UpdateSettings(func(s *Settings) { s.BgImage = tok })
	return nil
}
