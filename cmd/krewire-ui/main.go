package main

import (
	"context"
	"fmt"
	"os"

	"go.krewire.com/ui/node"
)

func renderBanner(title string) string {
	card := node.Card(node.CardProps{Class: "kui-card"}, node.Text(title))
	html, err := card.RenderHTML(context.Background())
	if err != nil {
		return ""
	}
	return string(html)
}

func main() {
	fmt.Fprintln(os.Stdout, renderBanner("krewire-ui"))
}
