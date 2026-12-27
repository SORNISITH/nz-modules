package nzmodules

import (
	"fmt"
	"slices"
	"strings"

	mdengine "github.com/SORNISITH/md-engine"
)

// Node [Public]: one box; Kind is out, part, custom or the name of a module.
type Node struct {
	Col   float64 `json:"col"`
	Row   float64 `json:"row"`
	Kind  string  `json:"kind"`
	Title string  `json:"title"`
	Sub   string  `json:"text"`
}

// Graph [Public]: one architecture drawing; Wires are pairs of node numbers.
type Graph struct {
	Name  string   `json:"-"`
	Note  string   `json:"note"`
	Frame string   `json:"frame"`
	From  float64  `json:"from"`
	To    float64  `json:"to"`
	Nodes []Node   `json:"boxes"`
	Wires [][2]int `json:"lines"`
}

const (
	boxW, boxH       = 145.0, 74.0
	colStep, rowStep = 185.0, 106.0
)

var graphs = []Graph{
	{
		Name: "First version", Note: "Start small: one Go program and one database. That is enough for your first users.",
		Frame: "Go backend, one binary", From: 1, To: 4,
		Nodes: []Node{
			{0, 1, "out", "Clients", "web, mobile, API"}, {1, 1, "router", "Router", "Gin or your own"},
			{2, 1, "auth-api", "Login", "auth-api"}, {3, 1, "auth-perm", "Permissions", "auth-perm"},
			{4, 1, "yours", "Your features", "orders, chat, ..."}, {5, 1, "db-connector", "Database", "db-connector"},
			{1, 0, "md-engine", "Docs", "md-engine"}, {1, 2, "error-ui", "Error pages", "error-ui"}, {2, 2, "auth-ui", "Login pages", "auth-ui"},
			{3, 2, "auth-perm-ui", "Manager page", "auth-perm-ui"},
			{4, 0, "pay-api", "Payments", "pay-api"}, {4, 2, "file-api", "File uploads", "file-api"}, {5, 0, "mail-api", "Emails", "mail-api"}, {5, 2, "job-api", "Background jobs", "job-api"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {1, 6}, {1, 7}, {8, 2}, {9, 3}, {4, 10}, {4, 11}, {4, 12}, {4, 13}},
	},
	{
		Name: "SSR website", Note: "The server sends finished HTML. Good for shops, blogs, dashboards and search engines.",
		Frame: "Go web server", From: 1, To: 4,
		Nodes: []Node{
			{0, 1, "out", "Browser", "gets ready HTML"}, {1, 1, "router", "Router", "Gin or your own"},
			{2, 1, "auth-api", "Login", "auth-api, cookie"}, {3, 1, "auth-perm", "Permissions", "auth-perm"},
			{4, 1, "yours", "Page handlers", "load the data"}, {5, 1, "db-connector", "Database", "db-connector"},
			{4, 2, "yours", "HTML templates", "templ, html/template"}, {4, 0, "open:cache", "Page cache", "add a module"},
			{1, 0, "yours", "Static files", "CSS, JS, images"}, {1, 2, "error-ui", "Error pages", "error-ui"}, {2, 2, "auth-ui", "Login pages", "auth-ui"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {4, 6}, {4, 7}, {1, 8}, {1, 9}, {10, 2}},
	},
	{
		Name: "API backend", Note: "Go sends JSON. The screens are a separate app, such as React or a mobile app.",
		Frame: "Go API server", From: 1, To: 4,
		Nodes: []Node{
			{0, 0, "out", "Web app", "React, Vue"}, {0, 1, "out", "Mobile app", "iOS, Android"}, {0, 2, "out", "Other servers", "webhooks"},
			{1, 1, "router", "API router", "Gin or your own"}, {2, 1, "auth-api", "Login", "auth-api, token"}, {3, 1, "auth-perm", "Permissions", "auth-perm"},
			{4, 1, "yours", "API handlers", "JSON, REST"}, {5, 1, "db-connector", "Database", "db-connector"},
			{1, 0, "md-engine", "API docs", "md-engine"}, {4, 2, "job-api", "Background jobs", "job-api"}, {4, 0, "pay-api", "Payments", "pay-api"}, {5, 0, "open:cache", "Cache", "add a module"},
		},
		Wires: [][2]int{{0, 3}, {1, 3}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 7}, {3, 8}, {6, 9}, {6, 10}, {6, 11}},
	},
	{
		Name: "Realtime (SSE)", Note: "The server pushes news to an open page: chat, live prices, notifications. SSE goes one way and is simple; use WebSocket when both sides talk a lot.",
		Frame: "Go server", From: 1, To: 4,
		Nodes: []Node{
			{0, 1, "out", "Browser", "EventSource"}, {1, 1, "router", "Router", "Gin or your own"},
			{2, 1, "auth-api", "Login", "auth-api"}, {3, 1, "auth-perm", "Permissions", "auth-perm"},
			{4, 1, "yours", "Live stream", "SSE handler"}, {5, 1, "db-connector", "Database", "db-connector"},
			{3, 0, "yours", "Your features", "new message, price"}, {4, 0, "open:events", "Event hub", "add a module"},
			{5, 0, "open:pubsub", "Pub/sub", "add a module"}, {4, 2, "open:websocket", "WebSocket", "add a module"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {3, 6}, {6, 7}, {7, 4}, {7, 8}, {4, 9}},
	},
	{
		Name: "AI chat", Note: "Your server calls the AI model and streams the answer with SSE. The API key stays on the server, never in the browser.",
		Frame: "Go backend", From: 1, To: 4,
		Nodes: []Node{
			{0, 1, "out", "Browser", "shows text live"}, {1, 1, "router", "Router", "Gin or your own"},
			{2, 1, "auth-api", "Login", "auth-api"}, {3, 1, "auth-perm", "Permissions", "auth-perm"},
			{4, 1, "yours", "Chat handler", "prompt, SSE answer"}, {5, 1, "out", "AI model", "cloud or local"},
			{4, 0, "open:limits", "Usage limits", "add a module"}, {5, 0, "db-connector", "Chat history", "db-connector"}, {4, 2, "open:search", "Document search", "add a module"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {4, 6}, {4, 7}, {4, 8}},
	},
	{
		Name: "Background jobs", Note: "Slow work runs after the answer: emails, reports, images. The user does not wait.",
		Frame: "Go backend", From: 1, To: 5,
		Nodes: []Node{
			{0, 1, "out", "Clients", "web, mobile, API"}, {1, 1, "router", "Router", "Gin or your own"},
			{2, 1, "auth-api", "Login", "auth-api"}, {3, 1, "yours", "Your features", "add a job, answer"},
			{4, 1, "job-api", "Job queue", "job-api"}, {5, 1, "yours", "Worker", "your function"},
			{4, 0, "job-api", "Scheduler", "job-api"}, {5, 0, "mail-api", "Email sender", "mail-api"}, {5, 2, "db-connector", "Database", "db-connector"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {6, 4}, {5, 7}, {5, 8}},
	},
	{
		Name: "SQL or NoSQL", Note: "Your code talks to a Go interface, so the database can change later. Start with SQL if you are not sure.",
		Frame: "Go backend", From: 0, To: 3.33,
		Nodes: []Node{
			{0, 0, "yours", "Your features", "orders, chat, ..."}, {0, 2, "auth-api", "Login", "auth-api"},
			{1.67, 1, "yours", "Store interface", "save, find, delete"},
			{3.33, 0, "db-connector", "SQL", "db-connector"}, {3.33, 1, "open:nosql", "NoSQL", "add a module"}, {3.33, 2, "open:kv", "Key-value", "add a module"},
			{5, 0, "out", "Tables", "Postgres, MySQL"}, {5, 1, "out", "Documents", "MongoDB, DynamoDB"}, {5, 2, "out", "Cache, sessions", "Redis, Valkey"},
		},
		Wires: [][2]int{{0, 2}, {1, 2}, {2, 3}, {2, 4}, {2, 5}, {3, 6}, {4, 7}, {5, 8}},
	},
	{
		Name: "Serverless", Note: "The cloud starts your code for each request. Keep no files or state inside: use an outside database, not SQLite.",
		Frame: "Go function", From: 2, To: 4,
		Nodes: []Node{
			{0, 1, "out", "Clients", "web, mobile, API"}, {1, 1, "out", "HTTP gateway", "cloud provider"},
			{2, 1, "open:serverless", "Cloud adapter", "add a module"}, {3, 1, "auth-api", "Login", "auth-api"}, {4, 1, "yours", "Your features", "orders, chat, ..."},
			{5, 1, "db-connector", "Cloud database", "db-connector"}, {5, 0, "open:queue", "Queue", "add a module"}, {5, 2, "open:files", "File storage", "add a module"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {4, 6}, {4, 7}},
	},
	{
		Name: "Many users", Note: "Run the same program more than once. Keep sessions, cache and files outside it, so every copy sees the same data.",
		Frame: "same Go app", From: 2.33, To: 2.33,
		Nodes: []Node{
			{0, 1, "out", "Clients", "web, mobile, API"}, {1.17, 1, "out", "Load balancer", "Caddy, Nginx"},
			{2.33, 0, "yours", "App copy 1", "login, features"}, {2.33, 1, "yours", "App copy 2", "login, features"}, {2.33, 2, "yours", "App copy 3", "login, features"},
			{3.67, 1, "db-connector", "Database", "db-connector"}, {3.67, 0, "open:cache", "Shared cache", "add a module"}, {3.67, 2, "open:files", "File storage", "add a module"},
			{5, 1, "out", "Backup, replica", "Postgres, MySQL"},
		},
		Wires: [][2]int{{0, 1}, {1, 2}, {1, 3}, {1, 4}, {2, 5}, {3, 5}, {4, 5}, {2, 6}, {4, 7}, {5, 8}},
	},
}

// box [Private]: one box ready to draw.
type box struct {
	Node
	Class, Link string
	X, Y, Mid   float64
}

// drawing [Private]: one graph ready to draw.
type drawing struct {
	Graph
	Label          string
	FrameX, FrameW float64
	Boxes          []box
	Paths          []string
}

// drawings [Private]: places the boxes, lines and links of the graphs.
func drawings(graphs []Graph, modules []mdengine.Module, base string) []drawing {
	var all []drawing
	for _, g := range graphs {
		d := drawing{Graph: g, FrameX: 10 + g.From*colStep - 9, FrameW: (g.To-g.From)*colStep + boxW + 18}
		for _, n := range g.Nodes {
			b := box{Node: n, Class: n.Kind, X: 10 + n.Col*colStep, Y: 50 + n.Row*rowStep}
			b.Mid = b.X + boxW/2
			slot, open := strings.CutPrefix(n.Kind, "open:")
			versions := versionsOf(slot, modules)
			switch {
			case n.Kind == "out" || n.Kind == "yours" || n.Kind == "part" || n.Kind == "custom":
			case n.Kind == "router":
				b.Class, b.Link = "out", "#readme-use-another-router"
				b.Sub = count(n.Sub, len(versions))
			case open && len(versions) == 0:
				b.Class, b.Link = "open", addURL(slot+"-yourname")
			case open:
				b.Class, b.Link = "ready", base+"/modules/"+versions[0].Name
				b.Sub = count(cut(versions[0].Name, 17), len(versions)-1)
			default:
				b.Class = "ready"
				b.Sub = count(n.Sub, len(versions)-1)
				if slices.ContainsFunc(versions, func(m mdengine.Module) bool { return m.Name == slot }) {
					b.Link = base + "/modules/" + slot
				}
			}
			d.Boxes = append(d.Boxes, b)
		}
		var steps []string
		for _, w := range g.Wires {
			a, b := d.Boxes[w[0]], d.Boxes[w[1]]
			steps = append(steps, a.Title+" to "+b.Title)
			d.Paths = append(d.Paths, wire(a, b))
		}
		d.Label = g.Name + ": " + strings.Join(steps, ", ")
		all = append(all, d)
	}
	return all
}

// family [Private]: returns the part a module belongs to: auth-api-mongo is auth-api.
func family(name string) string {
	longest := ""
	for _, g := range graphs {
		for _, n := range g.Nodes {
			slot := strings.TrimPrefix(n.Kind, "open:")
			if slot != "out" && slot != "yours" && (name == slot || strings.HasPrefix(name, slot+"-")) && len(slot) > len(longest) {
				longest = slot
			}
		}
	}
	return longest
}

// versionsOf [Private]: returns every module of one part.
func versionsOf(slot string, modules []mdengine.Module) []mdengine.Module {
	var found []mdengine.Module
	for _, m := range modules {
		if family(m.Name) == slot {
			found = append(found, m)
		}
	}
	return found
}

// count [Private]: adds the number of other versions to a text.
func count(text string, others int) string {
	if others < 1 {
		return text
	}
	return fmt.Sprintf("%s +%d", text, others)
}

// wire [Private]: returns the SVG path from one box to another.
func wire(a, b box) string {
	switch {
	case a.Col == b.Col && a.Row < b.Row:
		return fmt.Sprintf("M%g %gV%g", a.Mid, a.Y+boxH, b.Y-2)
	case a.Col == b.Col:
		return fmt.Sprintf("M%g %gV%g", a.Mid, a.Y, b.Y+boxH+2)
	case a.Col > b.Col && a.Row == b.Row:
		return fmt.Sprintf("M%g %gH%g", a.X, a.Y+boxH/2, b.X+boxW+2)
	case a.Col > b.Col:
		return fmt.Sprintf("M%g %gH%gV%gH%g", a.X, a.Y+boxH/2, (a.X+b.X+boxW)/2, b.Y+boxH/2, b.X+boxW+2)
	case a.Row == b.Row:
		return fmt.Sprintf("M%g %gH%g", a.X+boxW, a.Y+boxH/2, b.X-2)
	}
	return fmt.Sprintf("M%g %gH%gV%gH%g", a.X+boxW, a.Y+boxH/2, (a.X+boxW+b.X)/2, b.Y+boxH/2, b.X-2)
}
