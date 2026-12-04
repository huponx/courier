package render

import (
	"strings"
	"testing"

	courierv1 "github.com/huponx/protogen/go/courier/v1"
)

// The finance notifications render in English and Vietnamese, with and without the optional keys.
func TestFinanceTemplates(t *testing.T) {
	r := New("en")
	budget := map[string]string{"workspace": "Home", "scope": "Food", "spent": "3,300,000 VND", "budget": "4,000,000 VND", "percent": "82", "link": "https://money.example.com/w/1/budgets"}
	noScope := map[string]string{"workspace": "Home", "spent": "8,500,000 VND", "budget": "10,000,000 VND", "percent": "85", "link": "https://money.example.com/w/1/budgets"}
	debt := func(state, kind string) map[string]string {
		return map[string]string{"name": "Hu", "workspace": "Home", "counterparty": "Nam", "amount": "1,000,000 VND", "due_on": "2026-11-17", "state": state, "kind": kind, "link": "https://money.example.com/w/1/debts/d1"}
	}
	planned := func(state, typ string) map[string]string {
		return map[string]string{"name": "Hu", "workspace": "Home", "type": typ, "amount": "250,000 VND", "note": "Rent", "due_on": "2026-11-20", "state": state, "link": "https://money.example.com/w/1/transactions"}
	}
	savings := func(state string) map[string]string {
		return map[string]string{"name": "Hu", "workspace": "Home", "goal": "House", "state": state, "amount": "120,000,000 VND", "target": "500,000,000 VND", "due_on": "2027-06-30",
			"percent": "24", "link": "https://money.example.com/w/1/savings/g1"}
	}
	access := func(level string) map[string]string {
		return map[string]string{"workspace": "Home", "account": "Savings", "level": level, "by": "An", "link": "https://money.example.com/w/1/accounts/a1"}
	}
	activity := map[string]string{"workspace": "Home", "actor": "An", "kind": "expense", "amount": "50,000 VND", "account": "Cash", "link": "https://money.example.com/w/1/transactions"}
	digest := map[string]string{"workspace": "Home", "actor": "An", "line": "-50,000 VND (Cash)", "link": "x", "count": "3", "items": "-50,000 VND (Cash)\n+10,000 VND (Cash)"}

	type tc struct {
		id   string
		ch   courierv1.Channel
		data map[string]string
		want string // in title+body
	}
	inApp := courierv1.Channel_CHANNEL_IN_APP
	email := courierv1.Channel_CHANNEL_EMAIL
	cases := []tc{
		{"finance_budget_warning", inApp, budget, "Food"},
		{"finance_budget_warning", inApp, noScope, "85%"},
		{"finance_budget_exceeded", inApp, budget, "4,000,000 VND"},
		{"finance_budget_exceeded", inApp, noScope, "10,000,000 VND"},
		{"finance_account_access", inApp, access("view"), "Savings"},
		{"finance_account_access", inApp, access("write"), "Savings"},
		{"finance_account_access", inApp, access("none"), "Savings"},
		{"finance_account_access", inApp, map[string]string{"workspace": "Home", "account": "Savings", "level": "view", "link": "x"}, "Savings"},
		{"finance_member_activity", inApp, activity, "50,000 VND"},
		{"finance_member_activity_digest", inApp, digest, "+10,000 VND (Cash)"},
	}
	for _, state := range []string{"soon", "today", "overdue"} {
		for _, kind := range []string{"lend", "borrow"} {
			cases = append(cases, tc{"finance_debt_due", inApp, debt(state, kind), "Nam"}, tc{"finance_debt_due", email, debt(state, kind), "https://money.example.com/w/1/debts/d1"})
		}
	}
	for _, state := range []string{"due", "overdue"} {
		for _, typ := range []string{"income", "expense", "transfer"} {
			cases = append(cases, tc{"finance_planned_due", inApp, planned(state, typ), "250,000 VND"}, tc{"finance_planned_due", email, planned(state, typ), "https://money.example.com/w/1/transactions"})
		}
	}
	for _, state := range []string{"monthly", "deadline", "overdue", "behind", "completed"} {
		cases = append(cases, tc{"finance_savings_reminder", inApp, savings(state), "House"}, tc{"finance_savings_reminder", email, savings(state), "https://money.example.com/w/1/savings/g1"})
	}
	// the due date and the percent are optional
	bare := savings("monthly")
	delete(bare, "due_on")
	delete(bare, "percent")
	cases = append(cases, tc{"finance_savings_reminder", inApp, bare, "120,000,000 VND"})
	// installments: both types, with and without the optional workspace
	inst := func(ws string) map[string]string {
		d := map[string]string{"name": "Laptop", "period": "2/6", "remaining": "2,000,000 ₫", "amount_due": "5,000,000 ₫", "account": "Visa", "due_on": "2026-12-05", "link": "https://money.example.com/w/1/installments/p1"}
		if ws != "" {
			d["workspace"] = ws
		}
		return d
	}
	for _, id := range []string{"finance_installment_due", "finance_installment_overdue"} {
		for _, ws := range []string{"Home", ""} {
			cases = append(cases, tc{id, inApp, inst(ws), "2,000,000 ₫"}, tc{id, inApp, inst(ws), "5,000,000 ₫"}, tc{id, inApp, inst(ws), "2/6"},
				tc{id, email, inst(ws), "https://money.example.com/w/1/installments/p1"}, tc{id, email, inst(ws), "Visa"})
		}
	}
	// debt period (optional), rate change, payment and its digest
	for _, loc := range []string{"en", "vi"} {
		withP := debt("soon", "borrow")
		withP["period"] = "5/240"
		for _, ch := range []courierv1.Channel{inApp, email} {
			a, err := r.Render(loc, "finance_debt_due", ch, withP)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := r.Render(loc, "finance_debt_due", ch, debt("soon", "borrow"))
			if !strings.Contains(a.Subject+a.Text+a.HTML, "5/240") || strings.Contains(b.Subject+b.Text+b.HTML, "5/240") {
				t.Errorf("%s debt_due period: %+v / %+v", loc, a, b)
			}
		}
		rate := map[string]string{"workspace": "Home", "counterparty": "Nam", "rate": "10.5%", "effective_on": "2026-12-01", "amount": "12,000,000 VND", "link": "x"}
		m, err := r.Render(loc, "finance_debt_rate_changed", inApp, rate)
		if err != nil || !strings.Contains(m.Text, "10.5%") || !strings.Contains(m.Text, money(loc, "12,000,000 VND")) || !strings.Contains(m.Text, date(loc, "2026-12-01")) || !strings.Contains(m.Text, "Nam") {
			t.Errorf("%s rate_changed: %v %+v", loc, err, m)
		}
		pay := map[string]string{"workspace": "Home", "actor": "An", "counterparty": "Nam", "amount": "3,000,000 VND", "link": "x"}
		m, err = r.Render(loc, "finance_debt_payment", inApp, pay)
		if err != nil || !strings.Contains(m.Subject+m.Text, "An") || !strings.Contains(m.Text, money(loc, "3,000,000 VND")) || !strings.Contains(m.Text, "Nam") || strings.Contains(m.Text, "()") || strings.Contains(m.Text, "5/240") {
			t.Errorf("%s debt_payment: %v %+v", loc, err, m)
		}
		pay["period"] = "5/240"
		m, err = r.Render(loc, "finance_debt_payment", inApp, pay)
		if err != nil || !strings.Contains(m.Text, "5/240") {
			t.Errorf("%s debt_payment period: %v %+v", loc, err, m)
		}
		m, err = r.Render(loc, "finance_debt_payment_digest", inApp, map[string]string{"workspace": "Home", "actor": "An", "count": "3", "items": "line one\nline two", "link": "x"})
		if err != nil || !strings.Contains(m.Subject, "An") || !strings.Contains(m.Subject, "3") || !strings.Contains(m.Text, "line two") {
			t.Errorf("%s debt_payment_digest: %v %+v", loc, err, m)
		}
	}
	// the note is optional
	noNote := planned("due", "expense")
	delete(noNote, "note")
	cases = append(cases, tc{"finance_planned_due", inApp, noNote, "250,000 VND"})
	for _, loc := range []string{"en", "vi"} {
		for _, c := range cases {
			m, err := r.Render(loc, c.id, c.ch, c.data)
			if err != nil {
				t.Fatalf("%s/%s: %v", loc, c.id, err)
			}
			all := m.Subject + "\n" + m.Text + "\n" + m.HTML
			if m.Subject == "" || m.Text == "" || strings.Contains(all, "{{") || strings.Contains(all, "<no value>") || strings.Contains(all, "%!") {
				t.Fatalf("%s/%s: not rendered: %+v", loc, c.id, m)
			}
			if !strings.Contains(all, money(loc, c.want)) {
				t.Errorf("%s/%s: %q is missing in %q", loc, c.id, c.want, all)
			}
			if c.ch == email && (m.HTML == "" || !strings.Contains(m.HTML, "<!doctype html>")) {
				t.Errorf("%s/%s: not in the layout", loc, c.id)
			}
		}
	}
	// the texts differ by state and by language
	soon, _ := r.Render("en", "finance_debt_due", inApp, debt("soon", "lend"))
	over, _ := r.Render("en", "finance_debt_due", inApp, debt("overdue", "lend"))
	vi, _ := r.Render("vi", "finance_debt_due", inApp, debt("overdue", "borrow"))
	if soon.Subject == over.Subject || strings.Contains(vi.Text, "owe") || !strings.Contains(vi.Text, "quá hạn") {
		t.Errorf("states: %q %q %q", soon.Subject, over.Subject, vi.Text)
	}
	due, _ := r.Render("en", "finance_planned_due", inApp, planned("due", "expense"))
	overdue, _ := r.Render("en", "finance_planned_due", inApp, planned("overdue", "expense"))
	viOver, _ := r.Render("vi", "finance_planned_due", inApp, planned("overdue", "income"))
	if due.Subject == overdue.Subject || !strings.Contains(viOver.Text, "Khoản thu") || !strings.Contains(viOver.Subject, "quá hạn") {
		t.Errorf("planned states: %q %q %q", due.Subject, overdue.Subject, viOver.Text)
	}
	iDue, _ := r.Render("en", "finance_installment_due", inApp, inst("Home"))
	iOver, _ := r.Render("en", "finance_installment_overdue", inApp, inst("Home"))
	viIOver, _ := r.Render("vi", "finance_installment_overdue", inApp, inst("Home"))
	if iDue.Subject == iOver.Subject || !strings.Contains(iOver.Text, "left of") || !strings.Contains(viIOver.Subject, "quá hạn") {
		t.Errorf("installment states: %q %q %q", iDue.Subject, iOver.Subject, viIOver.Subject)
	}
	// a title per state, in both languages
	titles := map[string]bool{}
	for _, state := range []string{"monthly", "deadline", "overdue", "behind", "completed"} {
		m, _ := r.Render("en", "finance_savings_reminder", inApp, savings(state))
		titles[m.Subject] = true
	}
	viDone, _ := r.Render("vi", "finance_savings_reminder", inApp, savings("completed"))
	viLate, _ := r.Render("vi", "finance_savings_reminder", inApp, savings("overdue"))
	if len(titles) != 5 || !strings.Contains(viDone.Subject, "Đã đạt") || !strings.Contains(viLate.Text, "quá ngày dự kiến") {
		t.Errorf("savings states: %v %q %q", titles, viDone.Subject, viLate.Text)
	}
}
