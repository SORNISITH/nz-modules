package nzmodules

import "strings"

// groups [Private]: titles of the left menu with their icon (lines on a 24x24 grid) and modules; your version "auth-api-mongo" goes to the group of auth-api.
var groups = []struct {
	Title, Icon string
	Modules     []string
}{
	{"Start and database", "M4 6c0-4 16-4 16 0v12c0 4-16 4-16 0zM4 6c0 4 16 4 16 0M4 12c0 4 16 4 16 0", []string{"app-kit", "settings-api", "db-connector", "db-table", "kit", "search-api", "import-api", "cloudflare-api"}},
	{"Login and users", "M9 4a4 4 0 1 0 0 8a4 4 0 1 0 0-8M2 20c0-6.5 14-6.5 14 0M16 4.3a4 4 0 0 1 0 7.4M18.5 15.2c2.2.8 3.5 2.4 3.5 4.8", []string{"auth-api", "auth-ui", "auth-perm", "auth-perm-ui", "phone-api", "user-api", "user-ui", "apikey-api", "member-api", "idcard-api", "staff-ui", "address-api"}},
	{"Payment and shop", "M5 5h14a3 3 0 0 1 3 3v8a3 3 0 0 1-3 3H5a3 3 0 0 1-3-3V8a3 3 0 0 1 3-3M2 10h20M6 15h4", []string{"pay-api", "pay-ui", "khqr-api", "invoice-api", "coupon-api", "ecommerce-ui", "storefront-ui", "auction-api", "auction-ui", "seller-api", "seller-ui", "pos-ui"}},
	{"Messages", "M6 4h12a3 3 0 0 1 3 3v7a3 3 0 0 1-3 3h-6l-5 4v-4H6a3 3 0 0 1-3-3V7a3 3 0 0 1 3-3M8 9h8M8 13h5", []string{"mail-api", "notify-api", "telegram-api", "live-api", "comment-api", "comment-ui", "contact-api", "newsletter-api", "webhook-api"}},
	{"Files and design", "M12 3l9 5-9 5-9-5zM3 12.5l9 5 9-5M3 17l9 5 9-5", []string{"file-api", "file-ui", "pdf-engine", "card-design-api", "card-design-ui", "map-ui", "export-api"}},
	{"Ready for a business", "M4 10v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8M4.5 4h15L22 9.5H2zM10 20v-5h4v5", []string{"booking-api", "booking-ui", "project-api", "project-ui", "repair-api", "repair-ui", "print-api", "print-ui", "ride-api", "ride-ui", "pcbuild-api", "pcbuild-ui", "invite-engine"}},
	{"Look and language", "M4 7h9M19 7h1M4 17h1M11 17h9M16 4.5a2.5 2.5 0 1 0 0 5a2.5 2.5 0 1 0 0-5M8 14.5a2.5 2.5 0 1 0 0 5a2.5 2.5 0 1 0 0-5", []string{"component-ui", "theme-ui", "layout-ui", "layout-module-app", "ui-studio", "dev-ui", "error-ui", "lang-api", "htmx-api", "wasm-api", "pinyin-ui"}},
	{"Safety and work", "M12 2.5l8 3V12c0 5-4 8-8 9.5C8 20 4 17 4 12V5.5zM8.5 12l2.5 2.5 4.5-5", []string{"guard-api", "audit-api", "backup-api", "job-api", "visit-api", "monitor-api", "md-engine"}},
}

const otherGroup, otherIcon = "More", "M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z"

// groupOf [Private]: returns the menu title of a module.
func groupOf(name string) string {
	title, longest := otherGroup, 0
	for _, g := range groups {
		for _, m := range g.Modules {
			if (name == m || strings.HasPrefix(name, m+"-")) && len(m) > longest {
				title, longest = g.Title, len(m)
			}
		}
	}
	return title
}

// layerOf [Private]: returns the small word beside a module in the menu, the same as in the table of web/home.md.
func layerOf(name string) string {
	switch name {
	case "db-connector", "db-table", "guard-api", "lang-api", "settings-api", "monitor-api":
		return "L1 Core"
	case "kit", "import-api", "invoice-api", "idcard-api":
		return "Helper"
	case "component-ui":
		return "Component"
	case "app-kit":
		return "L3 Platform"
	case "theme-ui", "layout-ui", "layout-module-app", "ui-studio", "dev-ui":
		return "Design"
	}
	if strings.HasSuffix(name, "-app") {
		return "L4 App"
	}
	if strings.HasSuffix(name, "-ui") {
		return "L2 Interface"
	}
	return "L2 Service"
}

// groupPlace [Private]: returns the place of a title in the menu, More is last.
func groupPlace(title string) int {
	for i, g := range groups {
		if g.Title == title {
			return i
		}
	}
	return len(groups)
}

// groupIcon [Private]: returns the icon of a title.
func groupIcon(title string) string {
	if at := groupPlace(title); at < len(groups) {
		return groups[at].Icon
	}
	return otherIcon
}
