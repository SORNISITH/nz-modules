package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestBrowser(t *testing.T) {
	for _, tool := range []string{"node", "chromium"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	script, err := os.ReadFile("browser.mjs")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir("../..")
	if _, err := os.Stat("../auth-api"); err != nil {
		t.Skip("the module folders are not here")
	}
	site := t.TempDir()
	if err := run(site, "", "..", 1.5, nil); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(site)))
	defer server.Close()
	out, err := exec.Command("node", "--input-type=module", "-e", string(script), server.URL, t.TempDir()).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
