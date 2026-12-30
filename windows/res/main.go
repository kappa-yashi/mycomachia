// Writes the icon, version and manifest that Windows reads from the program.
package main

import (
	"image/png"
	"os"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	f, err := os.Open("icon.png")
	check(err)
	img, err := png.Decode(f)
	check(err)
	icon, err := winres.NewIconFromResizedImage(img, []int{256, 128, 64, 48, 32, 24, 16})
	check(err)
	rs := winres.ResourceSet{}
	check(rs.SetIcon(winres.ID(1), icon))
	rs.SetManifest(winres.AppManifest{ExecutionLevel: winres.AsInvoker, DPIAwareness: winres.DPIPerMonitorV2, UseCommonControlsV6: true, Compatibility: winres.Win10AndAbove, LongPathAware: true})
	v := version.Info{FileVersion: [4]uint16{0, 1, 0, 0}, ProductVersion: [4]uint16{0, 1, 0, 0}}
	for k, s := range map[string]string{version.ProductName: "Mycomachia", version.FileDescription: "Mycomachia: Chess of the Fungal Realms", version.CompanyName: "kappa.yashi", version.LegalCopyright: "kappa.yashi", version.ProductVersion: "0.1.0", version.FileVersion: "0.1.0", version.OriginalFilename: "Mycomachia.exe"} {
		check(v.Set(version.LangDefault, k, s))
	}
	rs.SetVersionInfo(v)
	o, err := os.Create("rsrc_windows_amd64.syso")
	check(err)
	check(rs.WriteObject(o, winres.ArchAMD64))
	check(o.Close())
}
