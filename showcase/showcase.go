package showcase

import (
	"context"

	"go.krewire.com/ui/node"
)

// RenderBanner renders a Krewire UI card banner.
func RenderBanner(title string) string {
	card := node.Card(node.CardProps{Class: "kui-card"}, node.Text(title))
	html, err := card.RenderHTML(context.Background())
	if err != nil {
		return ""
	}
	return string(html)
}
