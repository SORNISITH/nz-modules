package nzmodules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	mdengine "github.com/SORNISITH/md-engine"
)

func TestAutoArchitecture(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":       "module github.com/you/shop-cart\n\nrequire (\n\tgithub.com/SORNISITH/auth-api v0.1.0\n\tgithub.com/SORNISITH/auth-ui v0.1.0 // indirect\n\tgithub.com/gin-gonic/gin v1.12.0\n)\n",
		"cart.go":      "package cart\n\ntype Store interface{ Save() error }\n\ntype Config struct {\n\tRouter any\n\tPrefix string\n\thidden int\n\t// Deprecated: use Store.\n\tOldStore string\n\tStore Store\n\tOnPaid func(id string)\n\tHooks []Store\n\tA, B, C, VeryLongSettingNameHere int\n}\n",
		"cart_test.go": "package cart\n\ntype Config struct{ Wrong int }\n",
		"broken.go":    "package {{{",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	module := mdengine.Module{Name: "shop-cart", Path: "github.com/you/shop-cart", Version: "v0.1.0", Dir: dir, Endpoints: []mdengine.Endpoint{{Method: "GET", Path: "/a/very/long/address/here"}}}
	g := autoArchitecture(module, nil)
	if g == nil {
		t.Fatal("no drawing")
	}
	var boxes []string
	for _, n := range g.Nodes {
		boxes = append(boxes, n.Kind+":"+n.Title)
	}
	want := "part:shop-cart part:Endpoints out:Request custom:Store custom:On Paid custom:Hooks custom:Prefix custom:A custom:B auth-api:auth-api"
	if got := strings.Join(boxes, " "); got != want {
		t.Errorf("boxes:\n%s\nwant:\n%s", got, want)
	}
	page, err := Page{Module: &module, Static: true}.Render()
	if err != nil || !strings.Contains(string(page), "Draw a better one") || !strings.Contains(string(page), `/draw#%7B%22module%22`) || strings.Contains(string(page), "ZgotmplZ") {
		t.Errorf("page is wrong: %v", err)
	}
	module.Name = "auth-api"
	page, err = Page{Module: &module, Static: true}.Render()
	if err != nil || !strings.Contains(string(page), "Edit a copy") || strings.Contains(string(page), "Made automatically") {
		t.Errorf("a drawing in modules/ must win: %v", err)
	}
	if autoArchitecture(mdengine.Module{Name: "x", Dir: t.TempDir()}, nil) != nil {
		t.Error("a folder without code has a drawing")
	}
}
