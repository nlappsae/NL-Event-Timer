// mkres builds the Windows resource object (icon, version info, manifest)
// that gets linked into NL Event Timer.exe.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: mkres <icon-dir> <version e.g. 0.1.0.0> <out.syso>")
		os.Exit(2)
	}
	iconDir, ver, out := os.Args[1], os.Args[2], os.Args[3]

	var imgs []image.Image
	for _, s := range []int{256, 128, 96, 64, 48, 40, 32, 24, 20, 16} {
		f, err := os.Open(filepath.Join(iconDir, fmt.Sprintf("icon_%d.png", s)))
		must(err)
		img, err := png.Decode(f)
		f.Close()
		must(err)
		imgs = append(imgs, img)
	}
	icon, err := winres.NewIconFromImages(imgs)
	must(err)

	rs := &winres.ResourceSet{}
	must(rs.SetIcon(winres.ID(1), icon))

	rs.SetManifest(winres.AppManifest{
		Identity:            winres.AssemblyIdentity{Name: "NL.Timer", Version: [4]uint16{0, 6, 0, 0}},
		Description:         "NL Event Timer",
		DPIAwareness:        winres.DPIPerMonitorV2,
		UseCommonControlsV6: true,
		ExecutionLevel:      winres.AsInvoker,
	})

	vi := version.Info{Timestamp: time.Now()}
	vi.SetFileVersion(ver)
	vi.SetProductVersion(ver)
	must(vi.Set(version.LangDefault, version.ProductName, "NL Event Timer"))
	must(vi.Set(version.LangDefault, version.FileDescription, "NL Event Timer - event countdown timer"))
	short := strings.TrimSuffix(strings.TrimSuffix(ver, ".0"), ".0")
	must(vi.Set(version.LangDefault, version.ProductVersion, short))
	must(vi.Set(version.LangDefault, version.FileVersion, short))
	must(vi.Set(version.LangDefault, version.CompanyName, "NL"))
	must(vi.Set(version.LangDefault, version.LegalCopyright, "© 2026 NL"))
	must(vi.Set(version.LangDefault, version.OriginalFilename, "NL Event Timer.exe"))
	must(vi.Set(version.LangDefault, version.InternalName, "nltimer"))
	rs.SetVersionInfo(vi)

	f, err := os.Create(out)
	must(err)
	defer f.Close()
	must(rs.WriteObject(f, winres.ArchAMD64))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "mkres:", err)
		os.Exit(1)
	}
}
