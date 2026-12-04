package render

import (
	"strings"
	"testing"

	courierv1 "github.com/huponx/protogen/go/courier/v1"
)

func TestDate(t *testing.T) {
	for _, c := range []struct{ loc, in, want string }{
		{"vi", "2026-12-04", "04/12/2026"},
		{"en", "2026-12-04", "Dec 4, 2026"},
		{"fr", "2026-12-04", "Dec 4, 2026"},
		{"vi", "", ""},
		{"vi", "soon", "soon"},
	} {
		if got := date(c.loc, c.in); got != c.want {
			t.Errorf("date(%q, %q) = %q, want %q", c.loc, c.in, got, c.want)
		}
	}
}

func TestMoney(t *testing.T) {
	for _, c := range []struct{ loc, in, want string }{
		{"vi", "1,250,000 VND", "1.250.000 VND"},
		{"vi", "-1,234.56 USD", "-1.234,56 USD"},
		{"vi", "12.50 USD", "12,50 USD"},
		{"en", "1,250,000 VND", "1,250,000 VND"},
		{"vi", "", ""},
		{"vi", "about 5 VND", "about 5 VND"},
		{"vi", "free", "free"},
	} {
		if got := money(c.loc, c.in); got != c.want {
			t.Errorf("money(%q, %q) = %q, want %q", c.loc, c.in, got, c.want)
		}
	}
}

func TestTemplatesShowDateAndMoneyInTheLocale(t *testing.T) {
	r := New("en")
	data := map[string]string{"workspace": "Home", "bill": "Rent", "direction": "payable", "amount": "1,250,000.50 VND", "due_on": "2026-12-04", "link": "x"}
	for loc, want := range map[string][]string{"vi": {"1.250.000,50 VND", "04/12/2026"}, "en": {"1,250,000.50 VND", "Dec 4, 2026"}} {
		m, err := r.Render(loc, "bill_due_soon", courierv1.Channel_CHANNEL_IN_APP, data)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(m.Text, w) {
				t.Errorf("%s: %q is missing in %q", loc, w, m.Text)
			}
		}
	}
}

func TestBudgetScopeInTheLocale(t *testing.T) {
	r := New("en")
	data := map[string]string{"workspace": "Home", "scope": "Bills", "scope_vi": "Hóa đơn", "scope_en": "Bills", "spent": "90,000 VND", "budget": "100,000 VND", "percent": "90", "link": "x"}
	for loc, want := range map[string]string{"vi": "Ngân sách Hóa đơn đã dùng 90%", "en": "Bills budget"} {
		m, err := r.Render(loc, "finance_budget_warning", courierv1.Channel_CHANNEL_IN_APP, data)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(m.Subject, want) {
			t.Errorf("%s: %q is missing in %q", loc, want, m.Subject)
		}
	}
	// a language the category has no name in falls back to scope
	delete(data, "scope_vi")
	m, _ := r.Render("vi", "finance_budget_warning", courierv1.Channel_CHANNEL_IN_APP, data)
	if !strings.Contains(m.Subject, "Bills") {
		t.Errorf("fallback: %q", m.Subject)
	}
}

func TestMemberActivityLine(t *testing.T) {
	r := New("en")
	base := map[string]string{"workspace": "Home", "link": "x", "amount": "1,250,000 VND", "account": "Cash"}
	with := func(kv ...string) map[string]string {
		d := map[string]string{}
		for k, v := range base {
			d[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			d[kv[i]] = kv[i+1]
		}
		return d
	}
	for _, c := range []struct {
		loc  string
		data map[string]string
		want string
	}{
		{"vi", with("kind", "income"), "Home: +1.250.000 VND (Cash)"},
		{"en", with("kind", "income"), "Home: +1,250,000 VND (Cash)"},
		{"vi", with("kind", "expense"), "Home: -1.250.000 VND (Cash)"},
		{"vi", with("kind", "transfer", "to_account", "Bank"), "Home: 1.250.000 VND (Cash → Bank)"},
		{"en", with("kind", "transfer", "to_account", "Bank"), "Home: 1,250,000 VND (Cash → Bank)"},
		// a caller that still sends the finished line
		{"vi", map[string]string{"workspace": "Home", "link": "x", "line": "-50,000 VND (Cash)"}, "Home: -50,000 VND (Cash)"},
	} {
		m, err := r.Render(c.loc, "finance_member_activity", courierv1.Channel_CHANNEL_IN_APP, c.data)
		if err != nil {
			t.Fatal(err)
		}
		if m.Text != c.want {
			t.Errorf("%s %v: got %q, want %q", c.loc, c.data["kind"], m.Text, c.want)
		}
	}
}
