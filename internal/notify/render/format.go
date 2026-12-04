package render

import (
	"strings"
	"time"
)

// The values of the events arrive as text in one fixed shape (a date is YYYY-MM-DD, an amount is what the services print:
// 1,250,000.50 VND), so a template shows them in the language of the template with `date` and `money`. A value of another
// shape is shown as it is, so a template never fails on data it does not know.

// date shows YYYY-MM-DD the way the locale writes a date: 04/12/2026 in vi, Dec 4, 2026 in the others.
func date(locale, s string) string {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return s
	}
	if locale == "vi" {
		return t.Format("02/01/2006")
	}
	return t.Format("Jan 2, 2006")
}

// money shows "1,250,000.50 VND" with the separators of the locale: 1.250.000,50 VND in vi.
func money(locale, s string) string {
	if locale != "vi" {
		return s
	}
	num, code, ok := strings.Cut(strings.TrimSpace(s), " ")
	if !ok || num == "" || strings.Contains(code, " ") {
		return s
	}
	for _, c := range num {
		if (c < '0' || c > '9') && c != ',' && c != '.' && c != '-' {
			return s
		}
	}
	r := strings.NewReplacer(",", ".", ".", ",")
	return r.Replace(num) + " " + code
}

func localeOf(dir string) string { return strings.ToLower(strings.TrimSpace(dir)) }

// tr is the value of key in the language of the template: `<key>_<locale>` when the caller sent it (a name that has one per
// language, like a category), else `key`. `{{tr . "scope"}}`.
func tr(locale string, data map[string]string, key string) string {
	if v := data[key+"_"+locale]; v != "" {
		return v
	}
	return data[key]
}
