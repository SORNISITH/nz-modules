// Command build:
//
//	go run ./cmd/build -out public -base /nz-modules
//	go run ./cmd/build -out public -local ..
//	go run ./cmd/build modules/my-module.json
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	mdengine "github.com/SORNISITH/md-engine"
	nzmodules "github.com/SORNISITH/nz-modules"
)

// siteURL [Private]: the website, for search engines.
const siteURL = "https://sornisith.github.io"

// googleFile [Private]: shows Google Search Console who owns the website.
const googleFile = "google6c828f04295c3235.html"

var validFile = regexp.MustCompile(`^modules/[a-z0-9][a-z0-9-]*\.json$`)

// entry [Private]: one file in modules/.
type entry struct {
	nzmodules.Entry
	name string
}

// main [Private]: builds the site, or checks only the files given as arguments.
func main() {
	log.SetFlags(0)
	out := flag.String("out", "public", "output folder")
	base := flag.String("base", "", "path before every link")
	local := flag.String("local", "", "read modules from folders here, not from the internet")
	scale := flag.Float64("scale", 1.5, "size of the pages, 0.5 to 3")
	flag.Parse()
	if err := run(*out, *base, *local, *scale, flag.Args()); err != nil {
		log.Fatal(err)
	}
}

// run [Private]: loads the modules and writes the pages.
func run(out, base, local string, scale float64, check []string) error {
	files, err := filepath.Glob("modules/*")
	if err != nil {
		return err
	}
	if len(check) > 0 {
		files = check
	}
	root, err := os.MkdirTemp("", "nz-modules-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	if local == "" {
		warm(files)
	}
	var modules []mdengine.Module
	var errs []error
	seen := map[string]string{}
	for _, file := range files {
		e, err := readEntry(file)
		if err == nil && seen[e.Module] != "" {
			err = fmt.Errorf("%s is already in %s", e.Module, seen[e.Module])
		}
		if err == nil && e.Private {
			log.Printf("private %s: only the name", e.name)
			continue
		}
		var module mdengine.Module
		if err == nil {
			seen[e.Module] = file
			module, err = load(e, filepath.Join(root, e.name), local)
		}
		switch {
		case err == nil:
			modules = append(modules, module)
			log.Printf("ok    %s %s", e.name, e.Version)
		case len(check) == 0 && !nzmodules.Official(e.Module):
			log.Printf("skip  %s: %v", file, err)
		default:
			errs = append(errs, fmt.Errorf("%s: %w", file, err))
		}
	}
	if err := errors.Join(errs...); err != nil || len(check) > 0 {
		return err
	}
	slices.SortFunc(modules, func(a, b mdengine.Module) int { return strings.Compare(a.Name, b.Name) })
	return write(out, base, scale, modules)
}

// warm [Private]: downloads all modules at the same time; load reports the errors.
func warm(files []string) {
	var wait sync.WaitGroup
	free := make(chan struct{}, 8)
	for _, file := range files {
		e, err := readEntry(file)
		if err != nil || e.Private {
			continue
		}
		wait.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			_, _, _ = download(e)
		})
	}
	wait.Wait()
}

// readEntry [Private]: reads and checks one module file.
func readEntry(file string) (entry, error) {
	var e entry
	if !validFile.MatchString(filepath.ToSlash(file)) {
		return e, errors.New("use modules/<name>.json with a-z, 0-9 and dash")
	}
	source, err := os.ReadFile(file)
	if err != nil {
		return e, err
	}
	e.name = strings.TrimSuffix(filepath.Base(file), ".json")
	if e.Entry, err = nzmodules.ParseEntry(source); err != nil {
		return e, err
	}
	return e, nil
}

// load [Private]: copies one module to dir and reads its docs.
func load(e entry, dir, local string) (mdengine.Module, error) {
	var none mdengine.Module
	source, released := filepath.Join(local, e.name), ""
	if local == "" {
		var err error
		if source, released, err = download(e); err != nil {
			return none, err
		}
	}
	// md-engine reads the module folders inside one root.
	root := filepath.Join(dir, "root")
	if err := os.CopyFS(filepath.Join(root, e.name), os.DirFS(source)); err != nil {
		return none, err
	}
	docs := mdengine.New(mdengine.Config{Root: root})
	if err := docs.Init(); err != nil {
		return none, err
	}
	modules, err := docs.Modules()
	if err != nil {
		return none, err
	}
	if len(modules) != 1 {
		return none, errors.New("go.mod is missing")
	}
	module := modules[0]
	if module.Path != e.Module {
		return none, fmt.Errorf("go.mod says %s", module.Path)
	}
	if strings.TrimSpace(module.Readme) == "" {
		return none, errors.New("README.md is missing or empty")
	}
	if !hasLicense(module.Files) {
		return none, errors.New("LICENSE is missing")
	}
	module.Name, module.Version, module.Dir = e.name, e.Version, filepath.Join(root, e.name)
	if released != "" {
		module.ReleaseDate = released
	}
	return module, nil
}

// hasLicense [Private]: reports whether the top folder has a license file.
func hasLicense(files []mdengine.FileEntry) bool {
	for _, file := range files {
		name := strings.ToUpper(file.Path)
		if !file.Dir && !strings.Contains(name, "/") && (strings.HasPrefix(name, "LICENSE") || strings.HasPrefix(name, "LICENCE") || strings.HasPrefix(name, "COPYING")) {
			return true
		}
	}
	return false
}

// download [Private]: gets one version from the public Go proxy without running its code.
func download(e entry) (dir, released string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "mod", "download", "-json", e.Module+"@"+e.Version)
	cmd.Dir = os.TempDir()
	cmd.Env = append(os.Environ(), "GOPROXY=https://proxy.golang.org", "GOPRIVATE=", "GONOPROXY=", "GONOSUMDB=", "GOSUMDB=sum.golang.org", "GOFLAGS=", "GOWORK=off")
	output, runErr := cmd.Output()
	var result struct{ Dir, Info, Error string }
	if err := json.Unmarshal(output, &result); err != nil {
		return "", "", errors.Join(runErr, err)
	}
	if result.Error != "" || runErr != nil {
		return "", "", fmt.Errorf("not on the public Go proxy: %s", result.Error)
	}
	info, err := os.ReadFile(result.Info)
	if err != nil {
		return "", "", err
	}
	var version struct{ Time time.Time }
	if err := json.Unmarshal(info, &version); err != nil {
		return "", "", err
	}
	return result.Dir, version.Time.Format(time.DateOnly), nil
}

// write [Private]: writes every page to the output folder.
func write(out, base string, scale float64, modules []mdengine.Module) error {
	pages := map[string]nzmodules.Page{"index.html": {Home: true}, "404.html": {}, filepath.Join("draw", "index.html"): {Draw: true}, filepath.Join("make", "index.html"): {Make: true}, filepath.Join("faq", "index.html"): {FAQ: true}}
	for i := range modules {
		pages[filepath.Join("modules", modules[i].Name, "index.html")] = nzmodules.Page{Module: &modules[i]}
	}
	if err := os.RemoveAll(filepath.Join(out, "modules")); err != nil {
		return err
	}
	addresses := []string{}
	for name, page := range pages {
		page.Modules, page.Base, page.Static, page.Scale, page.URL = modules, strings.TrimRight(base, "/"), true, scale, siteURL
		if page.Path() != "" {
			addresses = append(addresses, page.URL+page.Base+page.Path())
		}
		body, err := page.Render()
		if err != nil {
			return err
		}
		file := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, body, 0o644); err != nil {
			return err
		}
	}
	slices.Sort(addresses)
	if err := errors.Join(os.WriteFile(filepath.Join(out, "sitemap.xml"), nzmodules.Sitemap(addresses), 0o644), os.WriteFile(filepath.Join(out, "cover.png"), nzmodules.Cover, 0o644), os.WriteFile(filepath.Join(out, "angkor.svg"), nzmodules.Angkor, 0o644),
		os.WriteFile(filepath.Join(out, googleFile), []byte("google-site-verification: "+googleFile), 0o644)); err != nil {
		return err
	}
	log.Printf("wrote %d pages to %s", len(pages), out)
	return nil
}
