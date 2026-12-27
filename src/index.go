package src

import (
	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

var Index = constellation.Endpoint{
	Path: "/",
	Handler: constellation.HandlerSetup{
		Web: _index,
	},
}

func _index(r *constellation.Request) string {
	return elements.Div(constellation.WebComponent{
		Children: []any{
			elements.Span(constellation.WebComponent{
				Text: "Hello",
			}),
		},
	})
}
