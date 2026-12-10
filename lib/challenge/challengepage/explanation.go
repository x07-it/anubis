package challengepage

import (
	"html"
	"regexp"
)

//go:generate go tool github.com/a-h/templ/cmd/templ generate

// wikipediaLink matches an escaped Wikipedia anchor tag in translated text.
// The URL character set is restricted so that nothing in it can break out of
// the href attribute.
var wikipediaLink = regexp.MustCompile(`&lt;a href=&#34;(https://[a-z-]{2,12}\.wikipedia\.org/wiki/[A-Za-z0-9_-]+)&#34;&gt;(.*?)&lt;/a&gt;`)

// explanationHTML escapes translated text and turns the allowed reference
// anchors into controls for the inline explanation dialog.
func explanationHTML(text string) string {
	return wikipediaLink.ReplaceAllString(html.EscapeString(text), `<button type="button" class="cyber-link" data-cyber-dialog="anubis-info" aria-haspopup="dialog" aria-controls="anubis-info">$2</button>`)
}

func explanationText(text string) string {
	return wikipediaLink.ReplaceAllString(html.EscapeString(text), "$2")
}
