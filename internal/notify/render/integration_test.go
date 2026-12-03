package render

import (
	"strings"
	"testing"

	courierv1 "github.com/huponx/protogen/go/courier/v1"
)

// The login-failed notification of the integration service renders in English and Vietnamese for every reason, with and
// without the optional link.
func TestIntegrationTemplates(t *testing.T) {
	r := New("en")
	for _, loc := range []string{"en", "vi"} {
		for _, reason := range []string{"auth_failed", "credentials_unreadable", "action_required"} {
			for _, link := range []string{"", "https://bill.example.com/integrations"} {
				d := map[string]string{"name": "Hu", "provider": "EVN", "connection": "Home", "reason": reason}
				if link != "" {
					d["link"] = link
				}
				m, err := r.Render(loc, "integration_provider_login_failed", courierv1.Channel_CHANNEL_IN_APP, d)
				if err != nil {
					t.Fatalf("%s/%s: %v", loc, reason, err)
				}
				all := m.Subject + "\n" + m.Text
				if m.Subject == "" || m.Text == "" || strings.Contains(all, "{{") || strings.Contains(all, "<no value>") || strings.Contains(all, "%!") {
					t.Fatalf("%s/%s: not rendered: %+v", loc, reason, m)
				}
				if !strings.Contains(m.Text, "EVN") || !strings.Contains(m.Text, "Home") {
					t.Errorf("%s/%s: names missing in %q", loc, reason, m.Text)
				}
			}
		}
	}
	en, _ := r.Render("en", "integration_provider_login_failed", courierv1.Channel_CHANNEL_IN_APP, map[string]string{"provider": "EVN", "connection": "Home", "reason": "action_required"})
	if !strings.Contains(en.Text, "captcha") {
		t.Errorf("action_required text: %q", en.Text)
	}
}

// The usage-threshold notification renders in English and Vietnamese, with and without the optional link.
func TestIntegrationUsageThresholdTemplates(t *testing.T) {
	r := New("en")
	for _, loc := range []string{"en", "vi"} {
		for _, link := range []string{"", "https://evn.example.com/overview"} {
			d := map[string]string{"name": "Hu", "provider": "EVN", "connection": "Home", "month": "2026-12", "threshold": "300", "total": "312.4"}
			if link != "" {
				d["link"] = link
			}
			m, err := r.Render(loc, "integration_usage_threshold", courierv1.Channel_CHANNEL_IN_APP, d)
			if err != nil {
				t.Fatalf("%s: %v", loc, err)
			}
			all := m.Subject + "\n" + m.Text
			if m.Subject == "" || m.Text == "" || strings.Contains(all, "{{") || strings.Contains(all, "<no value>") || strings.Contains(all, "%!") {
				t.Fatalf("%s: not rendered: %+v", loc, m)
			}
			if !strings.Contains(m.Subject, "300") || !strings.Contains(m.Text, "Home") || !strings.Contains(m.Text, "312.4") || !strings.Contains(m.Text, "2026-12") {
				t.Errorf("%s: values missing in %q / %q", loc, m.Subject, m.Text)
			}
		}
	}
}
