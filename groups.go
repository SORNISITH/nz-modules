package nzmodules

import "strings"

// groups [Private]: titles of the left menu with their modules; your version "auth-api-mongo" goes to the group of auth-api.
var groups = []struct {
	Title   string
	Modules []string
}{
	{"Start and database", []string{"app-kit", "db-connector", "db-table", "search-api", "import-api"}},
	{"Login and users", []string{"auth-api", "auth-ui", "auth-perm", "auth-perm-ui", "phone-api", "user-api", "user-ui", "address-api"}},
	{"Payment and shop", []string{"pay-api", "pay-ui", "khqr-api", "invoice-api", "coupon-api", "ecommerce-ui"}},
	{"Messages", []string{"mail-api", "notify-api", "telegram-api", "live-api", "comment-api", "comment-ui", "contact-api", "newsletter-api"}},
	{"Files and design", []string{"file-api", "file-ui", "pdf-engine", "card-design-api", "card-design-ui"}},
	{"Ready for a business", []string{"booking-api", "booking-ui", "repair-api", "repair-ui", "print-api", "print-ui", "ride-api", "ride-ui", "pcbuild-api", "pcbuild-ui", "invite-engine"}},
	{"Look and language", []string{"theme-ui", "layout-ui", "layout-module-app", "error-ui", "lang-api"}},
	{"Safety and work", []string{"guard-api", "audit-api", "backup-api", "job-api", "md-engine"}},
}

const otherGroup = "More"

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

// groupPlace [Private]: returns the place of a title in the menu, More is last.
func groupPlace(title string) int {
	for i, g := range groups {
		if g.Title == title {
			return i
		}
	}
	return len(groups)
}
