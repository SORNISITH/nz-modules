package nzmodules

import (
	"go/ast"
	"regexp"
	"slices"
	"strings"

	mdengine "github.com/SORNISITH/md-engine"
)

// socket [Private]: one kind of setting that many modules have, with its color.
type socket struct {
	Key, Title, Color string
	Plug, Job, From   string // what you give, what it is for, the module it comes from
	fields            []string
}

var sockets = []socket{
	{"router", "Router", "#1f5fa8", "Router: r", "The door. The module opens its addresses in your app.", "gin", []string{"Router"}},
	{"db", "Database", "#1a7f37", "DB: db.DB", "The memory. The module saves its data here.", "db-connector", []string{"DB", "Dialect", "Database", "DSN"}},
	{"auth", "Login", "#e0661f", "Auth: auth", "Who is this person?", "auth-api", []string{"Auth"}},
	{"admin", "Rights", "#c0392b", "Admin: isAdmin", "Who may manage it?", "auth-perm", []string{"Admin", "Admins", "AdminEmails", "Allow", "May", "Manager"}},
	{"ui", "Pages", "#7a4fb5", "UI: fileui.New(...)", "What people see. Another module goes in here.", "a *-ui module", []string{"UI"}},
	{"prefix", "Address", "#0b7f86", "Prefix: \"/files\"", "Where people open it.", "", []string{"Prefix", "Path", "RoutePrefix"}},
	{"look", "Look", "#b8407f", "Title: \"My files\"", "Its title and colors. For all pages at once: theme-ui.", "theme-ui", []string{"Title", "Theme", "Style", "Scale", "CSS", "Header"}},
	{"words", "Words", "#8a6d00", "Lang: \"km\"", "Its language, and your own words for its texts.", "", []string{"Lang", "Languages", "Texts"}},
	{"events", "Events", "#5a6572", "OnChange: tellMe", "Your function. The module calls it when something happens.", "", nil},
}

// Place [Public]: the file where people change it, see the four places on the Overview.
func (s socket) Place() string {
	switch s.Key {
	case "prefix", "look", "words":
		return "app.config"
	}
	return "main.go"
}

// ownSocket [Private]: the settings that only this module has.
var ownSocket = socket{Key: "own", Title: "Its own", Color: "#222"}

// otherMeaning [Private]: fields with the name of a socket that are something else.
var otherMeaning = map[string]bool{"search-api.Title": true, "layout-module-app.UI": true}

// setting [Private]: one field of Config; Need: "must", "case" = only in some cases, "" = it has a default.
type setting struct {
	Name, Note, Need string
	Socket           socket
}

// configModel [Private]: the Config of one module, nil fields without a Config.
type configModel struct {
	Name     string
	Settings []setting
}

var (
	alwaysNeeded = regexp.MustCompile(`^required\s*($|[,:;])`)
	eventName    = regexp.MustCompile(`^(On|Before)[A-Z]`)
	configHead   = regexp.MustCompile("(?m)^#{2,4} .*Config")
	fieldRow     = regexp.MustCompile("^\\| *(`[A-Z]\\w*`(?:, *`[A-Z]\\w*`)*) *\\|(.*)\\| *$")
	fieldName    = regexp.MustCompile("`([A-Z]\\w*)`")
)

// socketOf [Private]: returns the kind of a setting.
func socketOf(module, name string) socket {
	if otherMeaning[module+"."+name] {
		return ownSocket
	}
	for _, s := range sockets {
		if slices.Contains(s.fields, name) || s.Key == "events" && eventName.MatchString(name) {
			return s
		}
	}
	return ownSocket
}

// readmeSettings [Private]: reads the first table under a heading with "Config": field -> last cell.
func readmeSettings(readme string) (names []string, notes map[string]string) {
	notes = map[string]string{}
	for _, head := range configHead.FindAllStringIndex(readme, -1) {
		_, text, _ := strings.Cut(readme[head[0]:], "\n")
		for line := range strings.Lines(text) {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") {
				break
			}
			row := fieldRow.FindStringSubmatch(line)
			if row == nil {
				if len(names) > 0 && !strings.HasPrefix(line, "|") {
					break
				}
				continue
			}
			cells := strings.Split(strings.ReplaceAll(row[2], `\|`, "\x00"), "|")
			note := strings.TrimSpace(strings.NewReplacer("\x00", "|", "`", "").Replace(cells[len(cells)-1]))
			for _, name := range fieldName.FindAllStringSubmatch(row[1], -1) {
				names = append(names, name[1])
				notes[name[1]] = note
			}
		}
		if len(names) > 0 {
			return names, notes
		}
	}
	return nil, notes
}

// configOf [Private]: reads the settings of a module from its code, and from its README what the code does not say.
func configOf(m mdengine.Module) configModel {
	model := configModel{Name: m.Name}
	names, notes := readmeSettings(m.Readme)
	add := func(name, note string) {
		if note == "" || !strings.Contains(note, "required") && strings.HasPrefix(notes[name], "required") {
			note = notes[name]
		}
		s := setting{Name: name, Note: note, Socket: socketOf(m.Name, name)}
		if alwaysNeeded.MatchString(note) {
			s.Need = "must"
			if s.Note = alwaysNeeded.ReplaceAllString(note, ""); s.Note == "" {
				s.Note = s.Socket.Job
			}
			s.Note = strings.TrimSpace(s.Note)
		} else if strings.Contains(note, "required") {
			s.Need = "case"
		}
		model.Settings = append(model.Settings, s)
	}
	var config *ast.StructType
	if m.Dir != "" {
		_, config, _ = parseConfig(m.Dir)
	}
	if config == nil {
		for _, name := range names {
			add(name, "")
		}
	} else {
		for _, field := range config.Fields.List {
			note := strings.Join(strings.Fields(field.Comment.Text()), " ")
			if strings.Contains(field.Doc.Text()+note, "Deprecated:") {
				continue
			}
			for _, name := range field.Names {
				if name.IsExported() {
					add(name.Name, note)
				}
			}
		}
	}
	place := map[string]int{"must": 0, "case": 1, "": 2}
	slices.SortStableFunc(model.Settings, func(a, b setting) int { return place[a.Need] - place[b.Need] })
	return model
}

// Has [Public]: tells the page how much a module needs this kind: "must", "case", "can" or "".
func (c configModel) Has(key string) string {
	for _, s := range c.Settings { // the strongest is first
		if s.Socket.Key == key {
			if s.Need == "" {
				return "can"
			}
			return s.Need
		}
	}
	return ""
}

// Needed [Public]: the settings you must give, and the ones for some cases.
func (c configModel) Needed() []setting {
	return slices.DeleteFunc(slices.Clone(c.Settings), func(s setting) bool { return s.Need == "" })
}

// Free [Public]: the settings with a default.
func (c configModel) Free() []setting {
	return slices.DeleteFunc(slices.Clone(c.Settings), func(s setting) bool { return s.Need != "" })
}

// Own [Public]: names of its own settings that you must give, and the number of the others.
func (c configModel) Own() (own struct {
	Must []setting
	More int
}) {
	for _, s := range c.Settings {
		if s.Socket.Key == ownSocket.Key && s.Need != "" {
			own.Must = append(own.Must, s)
		} else if s.Socket.Key == ownSocket.Key {
			own.More++
		}
	}
	return own
}
