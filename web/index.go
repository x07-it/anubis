package web

import (
	"context"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/a-h/templ"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/localization"
	htmltoken "golang.org/x/net/html"
)

func Base(title string, body templ.Component, impressum *config.Impressum, honeypot *config.Honeypot, localizer *localization.SimpleLocalizer) templ.Component {
	return base(title, body, impressum, honeypot, nil, nil, localizer)
}

func BaseWithChallengeAndOGTags(title string, body templ.Component, impressum *config.Impressum, honeypot *config.Honeypot, challenge *challenge.Challenge, rules *config.ChallengeRules, ogTags map[string]string, localizer *localization.SimpleLocalizer) templ.Component {
	return base(title, body, impressum, honeypot, struct {
		Rules     *config.ChallengeRules `json:"rules"`
		Challenge any                    `json:"challenge"`
	}{
		Challenge: challenge,
		Rules:     rules,
	}, ogTags, localizer)
}

func ErrorPage(msg, mail, code string, localizer *localization.SimpleLocalizer) templ.Component {
	return errorPage(msg, mail, code, localizer)
}

func Bench(localizer *localization.SimpleLocalizer) templ.Component {
	return bench(localizer)
}

// impressumText keeps configurable copy without fetching markup resources.
func impressumText(markup string) string {
	tokens := htmltoken.NewTokenizer(strings.NewReader(markup))
	var out strings.Builder
	var skip string
	for {
		switch tokens.Next() {
		case htmltoken.ErrorToken:
			return strings.TrimSpace(out.String())
		case htmltoken.StartTagToken, htmltoken.EndTagToken, htmltoken.SelfClosingTagToken:
			name, _ := tokens.TagName()
			switch string(name) {
			case "script", "style":
				if skip == "" {
					skip = string(name)
				} else if skip == string(name) {
					skip = ""
				}
			case "br", "p", "div", "li", "h1", "h2", "h3":
				if skip == "" {
					out.WriteByte('\n')
				}
			}
		case htmltoken.TextToken:
			if skip == "" {
				out.Write(tokens.Text())
			}
		}
	}
}

func honeypotLink(href string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := fmt.Fprintf(w, `<script type="ignore"><a href="%s">Don't click me</a></script>`, html.EscapeString(href)); err != nil {
			return err
		}
		return nil
	})
}
