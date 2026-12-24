package nzmodules

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

//go:embed modules/*.json
var entryFiles embed.FS

var (
	validModule  = regexp.MustCompile(`^github\.com/[A-Za-z0-9-]+/[A-Za-z0-9._-]+(/v[0-9]+)?$`)
	validVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)
	validKind    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

// Entry [Public]: one file in modules/.
type Entry struct {
	Module       string `json:"module"`
	Version      string `json:"version"`
	Architecture *Graph `json:"architecture"`
	// Private: true -> only a gray name in the menu
	Private bool `json:"private,omitempty"`
}

// ParseEntry [Public]: reads and checks one module file.
func ParseEntry(source []byte) (Entry, error) {
	var e Entry
	decoder := json.NewDecoder(bytes.NewReader(source))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&e); err != nil {
		return e, err
	}
	if !validModule.MatchString(e.Module) {
		return e, errors.New(`"module" must look like github.com/you/my-module`)
	}
	if e.Private {
		if !Official(e.Module) || e.Version != "" || e.Architecture != nil {
			return e, errors.New(`"private" is only for official modules, without version and architecture`)
		}
		return e, nil
	}
	if !validVersion.MatchString(e.Version) {
		return e, errors.New(`"version" must look like v0.1.0`)
	}
	if e.Architecture != nil {
		if err := e.Architecture.check(); err != nil {
			return e, fmt.Errorf("architecture: %w", err)
		}
	}
	return e, nil
}

// check [Private]: reports the first mistake in a drawing.
func (g Graph) check() error {
	if len(g.Nodes) == 0 || len(g.Nodes) > 18 || len(g.Wires) > 30 {
		return errors.New("use 1 to 18 boxes and at most 30 lines")
	}
	if utf8.RuneCountInString(g.Note) > 200 || utf8.RuneCountInString(g.Frame) > 30 {
		return errors.New("note: at most 200 letters, frame: at most 30")
	}
	if g.From < 0 || g.To > 5 || g.From > g.To {
		return errors.New("from and to must be columns from 0 to 5")
	}
	used := map[int]bool{}
	for _, w := range g.Wires {
		a, b := w[0], w[1]
		if a < 0 || b < 0 || a >= len(g.Nodes) || b >= len(g.Nodes) || a == b {
			return fmt.Errorf("line %v: use the numbers of two boxes, the first box is 0", w)
		}
		used[a], used[b] = true, true
	}
	for i, n := range g.Nodes {
		switch {
		case n.Col < 0 || n.Col > 5 || (n.Row != 0 && n.Row != 1 && n.Row != 2):
			return fmt.Errorf("box %q: col is 0 to 5, row is 0, 1 or 2", n.Title)
		case n.Title == "" || utf8.RuneCountInString(n.Title) > 16 || utf8.RuneCountInString(n.Sub) > 20:
			return fmt.Errorf("box %q: title at most 16 letters, text at most 20", n.Title)
		case !validKind.MatchString(n.Kind):
			return fmt.Errorf("box %q: kind is out, part, custom or a module name", n.Title)
		case !used[i]:
			return fmt.Errorf("box %q has no line", n.Title)
		}
		for _, other := range g.Nodes[:i] {
			if gap := n.Col - other.Col; n.Row == other.Row && gap > -0.9 && gap < 0.9 {
				return fmt.Errorf("box %q covers %q", n.Title, other.Title)
			}
		}
	}
	return nil
}

// entries [Private]: returns every correct file in modules/ by name.
func entries() map[string]Entry {
	all := map[string]Entry{}
	files, _ := entryFiles.ReadDir("modules")
	for _, file := range files {
		source, err := entryFiles.ReadFile("modules/" + file.Name())
		if err != nil {
			continue
		}
		if e, err := ParseEntry(source); err == nil {
			all[strings.TrimSuffix(file.Name(), ".json")] = e
		}
	}
	return all
}
