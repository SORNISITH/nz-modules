package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	files := func(files map[string]string) {
		for name, content := range files {
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	files(map[string]string{
		"modules/good.json":         `{"module":"github.com/you/good","version":"v1.0.0"}`,
		"src/good/go.mod":           "module github.com/you/good\n",
		"src/good/good.go":          "package good\n\ntype Config struct{ Size int }\n",
		"src/good/README.md":        "# good\n\nA good one.\n\n<script>alert(1)</script>\n",
		"src/good/LICENSE":          "MIT",
		"modules/secret.json":       `{"module":"github.com/SORNISITH/secret","private":true}`,
		"src/secret/go.mod":         "module github.com/SORNISITH/secret\n",
		"src/secret/README.md":      "# secret text",
		"src/secret/LICENSE":        "MIT",
		"modules/good-extra.json":   `{"module":"github.com/you/good-extra","version":"v1.0.0"}`,
		"src/good-extra/go.mod":     "module github.com/you/good-extra\n",
		"src/good-extra/README.md":  "# x",
		"src/good-extra/LICENSE":    "MIT",
		"modules/no-license.json":   `{"module":"github.com/you/no-license","version":"v1.0.0"}`,
		"src/no-license/go.mod":     "module github.com/you/no-license\n",
		"src/no-license/README.md":  "# x",
		"public/modules/old/x.html": "old",
	})
	if err := run("public", "/base", "src", 1.25, nil); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("public/modules/good/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "alert(1)") {
		t.Error("a script from a README is on the page")
	}
	if !strings.Contains(string(page), "--scale:1.25\"") {
		t.Error("the scale is not on the page")
	}
	if !strings.Contains(string(page), "Config.Size") {
		t.Error("no automatic drawing")
	}
	if first, second := strings.Index(string(page), `href="/base/modules/good"`), strings.Index(string(page), `href="/base/modules/good-extra"`); first < 0 || second < first {
		t.Error("good must come before good-extra in the menu")
	}
	for _, gone := range []string{"public/modules/no-license", "public/modules/secret", "public/modules/old"} {
		if _, err := os.Stat(gone); err == nil {
			t.Errorf("%s exists", gone)
		}
	}
	files(map[string]string{
		"modules/other-name.json":  `{"module":"github.com/SORNISITH/auth-api","version":"v1.0.0"}`,
		"src/other-name/go.mod":    "module github.com/you/good\n",
		"modules/extra.json":       `{"module":"github.com/you/good","version":"v1.0.0","run":"x"}`,
		"modules/bad-module.json":  `{"module":"-x","version":"v1.0.0"}`,
		"modules/bad-version.json": `{"module":"github.com/you/good","version":"main"}`,
		"modules/notes.txt":        "x",
	})
	for file, want := range map[string]string{
		"modules/no-license.json":  "LICENSE is missing",
		"modules/other-name.json":  "go.mod says",
		"modules/extra.json":       "unknown field",
		"modules/bad-module.json":  "must look like",
		"modules/bad-version.json": "must look like",
		"modules/notes.txt":        "use modules/",
	} {
		if err := run("public", "", "src", 1, []string{file}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", file, err, want)
		}
	}
	if err := run("public", "", "src", 1, nil); err == nil {
		t.Error("a broken official module was skipped")
	}
}
