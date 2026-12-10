package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/localization"
	"github.com/a-h/templ"
)

func TestBasePrefixInLinks(t *testing.T) {
	tests := []struct {
		name       string
		basePrefix string
		wantInLink string
	}{
		{
			name:       "no prefix",
			basePrefix: "",
			wantInLink: "/.within.website/x/cmd/anubis/api/",
		},
		{
			name:       "with rififi prefix",
			basePrefix: "/rififi",
			wantInLink: "/rififi/.within.website/x/cmd/anubis/api/",
		},
		{
			name:       "with myapp prefix",
			basePrefix: "/myapp",
			wantInLink: "/myapp/.within.website/x/cmd/anubis/api/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original BasePrefix and restore after test
			origPrefix := anubis.BasePrefix
			defer func() { anubis.BasePrefix = origPrefix }()

			anubis.BasePrefix = tt.basePrefix

			// Create test impressum
			impressum := &config.Impressum{
				Footer: `<p>Test footer <a href="https://test.invalid/contact">contact</a></p>`,
				Page: config.ImpressumPage{
					Title: "Test Imprint",
					Body:  `<p>Test imprint body</p><img src="https://test.invalid/img"><iframe src="https://test.invalid/frame"></iframe><script>unexpected script</script>`,
				},
			}

			// Create localizer using a dummy request
			req := httptest.NewRequest("GET", "/", nil)
			localizer := &localization.SimpleLocalizer{}
			localizer.Localizer = localization.NewLocalizationService().GetLocalizerFromRequest(req)

			// Render the base template to a buffer
			var buf strings.Builder
			component := base(tt.name, templ.NopComponent, impressum, &config.Honeypot{Enabled: true, Implementation: "naive"}, nil, nil, localizer)
			err := component.Render(context.Background(), &buf)
			if err != nil {
				t.Fatalf("failed to render template: %v", err)
			}

			output := buf.String()

			// Check that honeypot link includes the base prefix
			if !strings.Contains(output, `href="`+tt.wantInLink+`honeypot/`) {
				t.Errorf("honeypot link does not contain base prefix %q\noutput: %s", tt.wantInLink, output)
			}

			for _, fragment := range []string{
				`href="` + tt.basePrefix + `/.within.website/x/xess/static/anubis-cyber.css?`,
				`src="` + tt.basePrefix + `/.within.website/x/xess/static/anubis-dialog.js?`,
				`data-cyber-dialog="anubis-info" aria-haspopup="dialog"`,
				`data-cyber-dialog="anubis-imprint" aria-haspopup="dialog"`,
				`id="anubis-info" aria-labelledby="anubis-info-title"`,
				`id="anubis-imprint" aria-labelledby="anubis-imprint-title"`,
				"Test imprint body",
				"Test footer contact",
			} {
				if !strings.Contains(output, fragment) {
					t.Errorf("rendered base is missing %q", fragment)
				}
			}
			if strings.Contains(output, "https://test.invalid") || strings.Contains(output, "unexpected script") {
				t.Error("rendered base includes active imprint markup")
			}
			if strings.Contains(output, localizer.T("version_info")) {
				t.Error("rendered base includes the public version label")
			}
		})
	}
}

func TestHoneypotLinkEscapesHref(t *testing.T) {
	var out strings.Builder
	if err := honeypotLink(`/path" onclick="bad"><script>bad</script>`).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), `href="/path" onclick=`) || strings.Contains(out.String(), "<script>bad") {
		t.Fatalf("unsafe output: %s", out.String())
	}
}
