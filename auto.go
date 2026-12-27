package nzmodules

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	mdengine "github.com/SORNISITH/md-engine"
)

const maxSourceFile = 1 << 20

var (
	directRequire = regexp.MustCompile(`(?m)^\s*(?:require\s+)?(\S+)\s+v\S+\s*$`)
	wordEdge      = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

// autoArchitecture [Private]: makes a basic drawing from the code, nil without Go code.
func autoArchitecture(m mdengine.Module, modules []mdengine.Module) *Graph {
	if m.Dir == "" {
		return nil
	}
	pkg, settings := readConfig(m.Dir)
	if pkg == "" {
		return nil
	}
	g := &Graph{Frame: cut(m.Name, 30), Note: "Made automatically from the code. Orange boxes are settings of Config."}
	add := func(col, row float64, kind, title, text string) int {
		g.Nodes = append(g.Nodes, Node{col, row, kind, cut(title, 16), cut(text, 20)})
		return len(g.Nodes) - 1
	}
	line := func(from, to int) { g.Wires = append(g.Wires, [2]int{from, to}) }

	center := add(2, 1, "part", m.Name, "package "+pkg)
	if n := len(m.Endpoints); n > 0 {
		routes := add(1, 1, "part", "Endpoints", strconv.Itoa(n)+" in the list")
		line(add(0, 1, "out", "Request", m.Endpoints[0].Method+" "+m.Endpoints[0].Path), routes)
		line(routes, center)
	} else {
		line(add(0, 1, "out", "Your app", "calls the package"), center)
	}
	for i, place := range [][2]float64{{2, 0}, {2, 2}, {1, 0}, {1, 2}, {3, 0}, {3, 2}} {
		if i == len(settings) {
			break
		}
		setting := add(place[0], place[1], "custom", wordEdge.ReplaceAllString(settings[i], "$1 $2"), "Config."+settings[i])
		if place[0] == 3 {
			line(center, setting)
		} else {
			line(setting, center)
		}
	}
	for i, name := range usedModules(m.Dir, modules) {
		if i == 3 {
			break
		}
		line(center, add(5, []float64{1, 0, 2}[i], name, name, "used module"))
	}
	g.From, g.To = 2, 2
	for _, n := range g.Nodes {
		if n.Kind == "part" || n.Kind == "custom" {
			g.From, g.To = min(g.From, n.Col), max(g.To, n.Col)
		}
	}
	if g.check() != nil {
		return nil
	}
	return g
}

// parseConfig [Private]: returns the package name, its Config and the names of its interfaces.
func parseConfig(dir string) (string, *ast.StructType, map[string]bool) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	pkg, interfaces := "", map[string]bool{}
	var config *ast.StructType
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxSourceFile || strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		pkg = source.Name.Name
		for _, declaration := range source.Decls {
			general, ok := declaration.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range general.Specs {
				named, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				switch t := named.Type.(type) {
				case *ast.InterfaceType:
					interfaces[named.Name.Name] = true
				case *ast.StructType:
					if named.Name.Name == "Config" {
						config = t
					}
				}
			}
		}
	}
	return pkg, config, interfaces
}

// readConfig [Private]: returns the package name and the Config fields, replaceable parts first.
func readConfig(dir string) (string, []string) {
	pkg, config, interfaces := parseConfig(dir)
	if config == nil {
		return pkg, nil
	}
	var parts, simple []string
	for _, field := range config.Fields.List {
		if strings.Contains(field.Doc.Text()+field.Comment.Text(), "Deprecated:") {
			continue
		}
		for _, name := range field.Names {
			switch {
			case !name.IsExported() || name.Name == "Router":
			case replaceable(field.Type, interfaces):
				parts = append(parts, name.Name)
			default:
				simple = append(simple, name.Name)
			}
		}
	}
	return pkg, append(parts, simple...)
}

// replaceable [Private]: reports whether a field takes an interface of the package or a function.
func replaceable(t ast.Expr, interfaces map[string]bool) bool {
	switch t := t.(type) {
	case *ast.Ident:
		return interfaces[t.Name]
	case *ast.ArrayType:
		return replaceable(t.Elt, interfaces)
	case *ast.FuncType, *ast.InterfaceType:
		return true
	}
	return false
}

// usedModules [Private]: returns the listed modules that go.mod needs directly.
func usedModules(dir string, modules []mdengine.Module) []string {
	source, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil
	}
	var names []string
	for _, match := range directRequire.FindAllStringSubmatch(string(source), -1) {
		listed := slices.ContainsFunc(modules, func(m mdengine.Module) bool { return m.Path == match[1] })
		if name := path.Base(match[1]); (listed || Official(match[1])) && validKind.MatchString(name) {
			names = append(names, name)
		}
	}
	return names
}

// cut [Private]: shortens a text to a number of letters.
func cut(text string, letters int) string {
	if r := []rune(text); len(r) > letters {
		return string(r[:letters-1]) + "…"
	}
	return text
}
