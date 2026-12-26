package mcp

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vinaycharlie01/xdraw-go/internal/domain/diagram"
	"github.com/vinaycharlie01/xdraw-go/internal/domain/element"
)

// registerDiagrams adds the tools that place everything themselves.
func (t *tools) registerDiagrams(s *mcp.Server) {
	const where = " It makes the drawing, or adds to it below what is there."
	offer(s, "create_graph", "Draw a graph",
		"Draws boxes and the arrows between them, and places everything itself. For architectures, flowcharts, dependencies and org charts. "+
			"Edges alone are enough: boxes that only appear there are added. Groups draw a zone around their nodes."+where, adds, t.graph)
	offer(s, "create_from_mermaid", "Draw Mermaid",
		"Draws a diagram that is written in Mermaid. It knows flowchart or graph, with shapes, styles, labels, subgraphs and colors, "+
			"and sequenceDiagram, with participants, messages, notes and loop, alt, opt and par blocks."+where, adds, t.mermaid)
}

type graphInput struct {
	drawingInput
	Title     string       `json:"title,omitempty" jsonschema:"Written above the diagram."`
	Direction string       `json:"direction,omitempty" jsonschema:"Where the arrows go: down (default), up, right or left."`
	Nodes     []nodeInput  `json:"nodes,omitempty" jsonschema:"The boxes, at most 200."`
	Edges     []edgeInput  `json:"edges,omitempty" jsonschema:"The arrows, at most 400."`
	Groups    []groupInput `json:"groups,omitempty" jsonschema:"Zones around nodes."`
}

type nodeInput struct {
	ID    string `json:"id" jsonschema:"A short name that no other node or group has."`
	Label string `json:"label,omitempty" jsonschema:"Text in the box; the id by default."`
	Shape string `json:"shape,omitempty" jsonschema:"rectangle (default), ellipse or diamond; box, circle and decision also work."`
	Color string `json:"color,omitempty" jsonschema:"blue, green, orange, purple, red, yellow, teal, pink or gray, or a hex code."`
	Group string `json:"group,omitempty" jsonschema:"Id of the group it is in."`
}

type edgeInput struct {
	From  string `json:"from" jsonschema:"Id or label of a node or group; a new name adds a box."`
	To    string `json:"to" jsonschema:"Id or label of a node or group; a new name adds a box."`
	Label string `json:"label,omitempty"`
	Style string `json:"style,omitempty" jsonschema:"solid (default), dashed or dotted."`
	Both  bool   `json:"bidirectional,omitempty" jsonschema:"An arrowhead at both ends."`
}

type groupInput struct {
	ID     string `json:"id"`
	Label  string `json:"label,omitempty" jsonschema:"Title of the zone; the id by default."`
	Parent string `json:"parent,omitempty" jsonschema:"Id of the group around it."`
}

func (t *tools) graph(ctx context.Context, in graphInput) (string, *changed, error) {
	g := &diagram.Graph{Title: in.Title, Direction: in.Direction}
	texts := make([]string, 0, 1+2*len(in.Nodes)+3*len(in.Edges)+2*len(in.Groups))
	texts = append(texts, in.Title)
	for _, n := range in.Nodes {
		g.Nodes = append(g.Nodes, diagram.Node{ID: n.ID, Label: n.Label, Shape: element.Type(n.Shape), Color: n.Color, Group: n.Group})
		texts = append(texts, n.ID, n.Label)
	}
	for _, e := range in.Edges {
		edge := diagram.Edge{From: e.From, To: e.To, Label: e.Label, Style: e.Style, EndHead: element.HeadArrow}
		if e.Both {
			edge.StartHead = element.HeadArrow
		}
		g.Edges = append(g.Edges, edge)
		texts = append(texts, e.From, e.To, e.Label)
	}
	for _, gr := range in.Groups {
		g.Groups = append(g.Groups, diagram.Group{ID: gr.ID, Label: gr.Label, Parent: gr.Parent})
		texts = append(texts, gr.ID, gr.Label)
	}
	for _, s := range texts {
		if err := short(s); err != nil {
			return "", nil, err
		}
	}
	d, err := t.drawings.Graph(ctx, in.Drawing, g)
	return t.changed("The diagram is drawn.", d, err)
}

type mermaidInput struct {
	drawingInput
	Source string `json:"source" jsonschema:"The Mermaid code, starting with flowchart, graph or sequenceDiagram."`
}

func (t *tools) mermaid(ctx context.Context, in mermaidInput) (string, *changed, error) {
	if in.Source == "" {
		return "", nil, errors.New("the Mermaid code is missing")
	}
	d, err := t.drawings.Mermaid(ctx, in.Drawing, in.Source)
	return t.changed("The diagram is drawn.", d, err)
}
