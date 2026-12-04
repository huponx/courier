package render

import (
	"strings"
	"testing"

	courierv1 "github.com/huponx/protogen/go/courier/v1"
)

// Every bill notification renders in English and Vietnamese on each channel (email, in-app; push reuses the in-app
// files), for a payable and a receivable bill, with and without the optional keys.
func TestBillTemplates(t *testing.T) {
	r := New("en")
	data := func(direction string, withCounterparty bool) map[string]string {
		d := map[string]string{"name": "Hu", "workspace": "Home", "bill": "Electricity", "direction": direction, "amount": "1,000,000 VND",
			"remaining": "400,000 VND", "due_on": "2026-12-10", "link": "https://bill.example.com/w/1/bills/b1"}
		if withCounterparty {
			d["counterparty"] = "EVN"
		}
		return d
	}
	events := []string{"bill_due_soon", "bill_due_today", "bill_overdue", "bill_partially_paid"}
	channels := []courierv1.Channel{courierv1.Channel_CHANNEL_EMAIL, courierv1.Channel_CHANNEL_IN_APP}
	titles := map[string]bool{}
	for _, loc := range []string{"en", "vi"} {
		for _, ev := range events {
			for _, dir := range []string{"payable", "receivable"} {
				for _, cp := range []bool{true, false} {
					for _, ch := range channels {
						m, err := r.Render(loc, ev, ch, data(dir, cp))
						if err != nil {
							t.Fatalf("%s/%s/%s: %v", loc, ev, dir, err)
						}
						all := m.Subject + "\n" + m.Text + "\n" + m.HTML
						if m.Subject == "" || m.Text == "" || strings.Contains(all, "{{") || strings.Contains(all, "<no value>") || strings.Contains(all, "%!") {
							t.Fatalf("%s/%s/%s: not rendered: %+v", loc, ev, dir, m)
						}
						if !strings.Contains(all, "Electricity") && ch == courierv1.Channel_CHANNEL_EMAIL {
							t.Errorf("%s/%s: bill name missing in %q", loc, ev, all)
						}
						if cp != strings.Contains(all, "EVN") {
							t.Errorf("%s/%s/%s: counterparty %v but text %q", loc, ev, dir, cp, all)
						}
						if ch == courierv1.Channel_CHANNEL_EMAIL && (m.HTML == "" || !strings.Contains(m.HTML, "<!doctype html>")) {
							t.Errorf("%s/%s: not in the layout", loc, ev)
						}
						if ch == courierv1.Channel_CHANNEL_IN_APP {
							titles[loc+ev+dir+m.Subject] = true
						}
					}
				}
			}
		}
	}
	want := map[string]string{
		"en receivable": "collect", "en payable": "pay", "vi receivable": "cần thu", "vi payable": "cần trả",
	}
	for k, w := range want {
		loc, dir, _ := strings.Cut(k, " ")
		m, _ := r.Render(loc, "bill_due_today", courierv1.Channel_CHANNEL_IN_APP, data(dir, true))
		if !strings.Contains(m.Text, w) {
			t.Errorf("%s: %q not in %q", k, w, m.Text)
		}
	}
	pp, _ := r.Render("en", "bill_partially_paid", courierv1.Channel_CHANNEL_IN_APP, data("payable", true))
	if !strings.Contains(pp.Text, "400,000 VND") {
		t.Errorf("the remaining is missing: %q", pp.Text)
	}
	if len(titles) != 2*4*2 {
		t.Errorf("titles: %d", len(titles))
	}
}

// The event notifications of billing (assigned, payment review, voided, failed) have an in-app text (push reuses it) in
// both languages and for both directions, with and without the optional actor.
func TestBillEventTemplates(t *testing.T) {
	r := New("en")
	for _, loc := range []string{"en", "vi"} {
		for _, ev := range []string{"bill_assigned", "bill_payment_review", "bill_payment_voided", "bill_payment_failed"} {
			for _, dir := range []string{"payable", "receivable"} {
				for _, actor := range []string{"Lan", ""} {
					d := map[string]string{"name": "Hu", "workspace": "Home", "bill": "Electricity", "direction": dir, "amount": "1,000,000 VND",
						"link": "https://bill.example.com/w/1/bills/b1"}
					if actor != "" {
						d["actor"] = actor
					}
					m, err := r.Render(loc, ev, courierv1.Channel_CHANNEL_IN_APP, d)
					if err != nil {
						t.Fatalf("%s/%s/%s: %v", loc, ev, dir, err)
					}
					all := m.Subject + "\n" + m.Text
					if m.Subject == "" || m.Text == "" || strings.Contains(all, "{{") || strings.Contains(all, "<no value>") || strings.Contains(all, "%!") {
						t.Fatalf("%s/%s/%s: not rendered: %+v", loc, ev, dir, m)
					}
					if !strings.Contains(m.Text, "Electricity") || !strings.Contains(m.Text, money(loc, "1,000,000 VND")) {
						t.Errorf("%s/%s/%s: bill or amount missing in %q", loc, ev, dir, m.Text)
					}
					if (ev == "bill_assigned" || ev == "bill_payment_voided") && actor != "" && !strings.Contains(m.Text, actor) {
						t.Errorf("%s/%s: actor missing in %q", loc, ev, m.Text)
					}
				}
			}
		}
	}
	voided, _ := r.Render("en", "bill_payment_voided", courierv1.Channel_CHANNEL_IN_APP, map[string]string{"workspace": "Home", "bill": "Rent", "direction": "payable", "amount": "1 VND", "link": "x"})
	if !strings.Contains(voided.Text, "unpaid") {
		t.Errorf("payable voided should say unpaid: %q", voided.Text)
	}
}
