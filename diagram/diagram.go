// Package diagram parses Mermaid flowcharts into typed nodes/edges, computes
// deterministic layered 2D box layouts, emits pure JSON CanvasOps (for Wave 4 Bright
// Extension Pages), and builds format-preserving source splices.
package diagram

import (
	"fmt"
	"regexp"
	"strings"

	"ofam.dev/o-edit/structdoc"
	"ofam.dev/o-tui/value"
	"ofam.dev/o-tui/views"
)

// Shape identifies the visual box shape of a Mermaid node.
type Shape string

const (
	ShapeRect    Shape = "rect"
	ShapeRound   Shape = "round"
	ShapeDiamond Shape = "diamond"
)

// Node is one parsed Mermaid diagram node.
type Node struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Shape Shape  `json:"shape"`
	Line  int    `json:"line"`
}

// Edge is one directed connection between two Mermaid nodes.
type Edge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Label  string `json:"label,omitempty"`
	Dashed bool   `json:"dashed,omitempty"`
	Line   int    `json:"line"`
}

// Graph is a parsed Mermaid flowchart/graph.
type Graph struct {
	Header    string `json:"header"` // e.g. "flowchart" or "graph"
	Direction string `json:"direction"`
	HeaderOff int    `json:"-"` // byte offset of direction token
	Nodes     []Node `json:"nodes"`
	Edges     []Edge `json:"edges"`
}

// PlacedNode is a laid-out box on the 2D Unicode canvas.
type PlacedNode struct {
	Node Node
	X, Y int
	W, H int
}

// Layout holds positioned boxes and the equivalent pure JSON CanvasOps.
type Layout struct {
	Boxes  []PlacedNode
	Ops    views.CanvasOps
	Width  int
	Height int
}

var (
	reHeader = regexp.MustCompile(`^(flowchart|graph)\s+(TD|TB|LR|RL|BT)\b`)
	reEdge   = regexp.MustCompile(`^(.+?)\s*(-->|-.->|==>)(?:\|([^|]*)\|)?\s*(.+)$`)
	reNode   = regexp.MustCompile(`^([A-Za-z0-9_]+)\s*(?:\["?([^"\]]+)"?\]|\("?([^")]+)"?\)|\{"?([^"}]+)"?\})?$`)
)

// Parse reads Mermaid flowchart/graph text into a Graph.
func Parse(text string) *Graph {
	g := &Graph{Header: "flowchart", Direction: "TD", HeaderOff: -1}
	nodeIdx := map[string]int{}
	addNode := func(raw string, line int) string {
		raw = strings.TrimSpace(raw)
		m := reNode.FindStringSubmatch(raw)
		if m == nil {
			id := strings.Fields(raw)[0]
			if _, ok := nodeIdx[id]; !ok {
				nodeIdx[id] = len(g.Nodes)
				g.Nodes = append(g.Nodes, Node{ID: id, Label: id, Shape: ShapeRect, Line: line})
			}
			return id
		}
		id := m[1]
		label, shape := id, ShapeRect
		switch {
		case m[2] != "":
			label, shape = m[2], ShapeRect
		case m[3] != "":
			label, shape = m[3], ShapeRound
		case m[4] != "":
			label, shape = m[4], ShapeDiamond
		}
		if i, ok := nodeIdx[id]; ok {
			if label != id {
				g.Nodes[i].Label = label
				g.Nodes[i].Shape = shape
			}
			return id
		}
		nodeIdx[id] = len(g.Nodes)
		g.Nodes = append(g.Nodes, Node{ID: id, Label: label, Shape: shape, Line: line})
		return id
	}

	off := 0
	for lineNo, rawLine := range strings.Split(text, "\n") {
		lineLen := len(rawLine) + 1
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "%%") || strings.HasPrefix(trimmed, "subgraph") || trimmed == "end" {
			off += lineLen
			continue
		}
		if m := reHeader.FindStringSubmatch(trimmed); m != nil {
			g.Header = m[1]
			g.Direction = m[2]
			if idx := strings.Index(rawLine, m[2]); idx >= 0 {
				g.HeaderOff = off + idx
			}
			off += lineLen
			continue
		}
		if m := reEdge.FindStringSubmatch(trimmed); m != nil {
			fromID := addNode(m[1], lineNo)
			toID := addNode(m[4], lineNo)
			g.Edges = append(g.Edges, Edge{
				From:   fromID,
				To:     toID,
				Label:  strings.TrimSpace(m[3]),
				Dashed: m[2] == "-.->",
				Line:   lineNo,
			})
			off += lineLen
			continue
		}
		if reNode.MatchString(trimmed) {
			addNode(trimmed, lineNo)
		}
		off += lineLen
	}
	return g
}

// ComputeLayout places all nodes in topological layers and emits pure JSON views.CanvasOps.
func ComputeLayout(g *Graph) Layout {
	if g == nil || len(g.Nodes) == 0 {
		return Layout{Ops: views.CanvasOps{Name: "mermaid"}}
	}
	rank := map[string]int{}
	for _, n := range g.Nodes {
		rank[n.ID] = 0
	}
	// Relax topological ranks (bounded by len(Nodes) to tolerate cycles cleanly).
	for pass := 0; pass < len(g.Nodes); pass++ {
		changed := false
		for _, e := range g.Edges {
			if rank[e.To] <= rank[e.From] && rank[e.From]+1 < len(g.Nodes) {
				rank[e.To] = rank[e.From] + 1
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	layers := map[int][]Node{}
	maxRank := 0
	for _, n := range g.Nodes {
		r := rank[n.ID]
		if r > maxRank {
			maxRank = r
		}
		layers[r] = append(layers[r], n)
	}

	horizontal := g.Direction == "LR" || g.Direction == "RL"
	var boxes []PlacedNode
	boxByID := map[string]PlacedNode{}
	maxW, maxH := 0, 0

	for r := 0; r <= maxRank; r++ {
		rowNodes := layers[r]
		cursor := 2
		for _, n := range rowNodes {
			bw := max(10, len([]rune(n.Label))+4)
			bh := 3
			var bx, by int
			if horizontal {
				bx = 2 + r*24
				by = cursor
				cursor += bh + 2
			} else {
				bx = cursor
				by = 1 + r*5
				cursor += bw + 4
			}
			pn := PlacedNode{Node: n, X: bx, Y: by, W: bw, H: bh}
			boxes = append(boxes, pn)
			boxByID[n.ID] = pn
			if bx+bw+2 > maxW {
				maxW = bx + bw + 2
			}
			if by+bh+2 > maxH {
				maxH = by + bh + 2
			}
		}
	}

	ops := views.CanvasOps{Name: "mermaid"}
	for _, b := range boxes {
		ops.Marks = append(ops.Marks, views.CanvasMark{
			X:      b.X,
			Y:      b.Y,
			Run:    views.TextRun{Text: "[" + b.Node.Label + "]", Style: value.Style{Tone: "accent"}},
			Target: value.ScopeRef{Ref: value.Ref{Kind: "mermaid_node", ID: b.Node.ID}},
		})
	}
	for _, e := range g.Edges {
		from, ok1 := boxByID[e.From]
		to, ok2 := boxByID[e.To]
		if !ok1 || !ok2 {
			continue
		}
		var x1, y1, x2, y2 int
		if horizontal {
			x1, y1 = from.X+from.W, from.Y+1
			x2, y2 = to.X-1, to.Y+1
		} else {
			x1, y1 = from.X+from.W/2, from.Y+from.H
			x2, y2 = to.X+to.W/2, to.Y-1
		}
		ops.Lines = append(ops.Lines, views.CanvasLine{
			X1: x1, Y1: y1, X2: x2, Y2: y2,
			Style: value.Style{Tone: "muted"},
		})
	}
	return Layout{Boxes: boxes, Ops: ops, Width: maxW, Height: maxH}
}

// SpliceFlipDirection returns a format-preserving splice flipping TD <-> LR.
func SpliceFlipDirection(text string, g *Graph) []structdoc.Splice {
	if g == nil || g.HeaderOff < 0 {
		return nil
	}
	next := "LR"
	if g.Direction == "LR" || g.Direction == "RL" {
		next = "TD"
	}
	return []structdoc.Splice{{Start: g.HeaderOff, End: g.HeaderOff + len(g.Direction), Text: next}}
}

// SpliceAddNode appends a new Mermaid node declaration at the end of text.
func SpliceAddNode(text, id, label string) []structdoc.Splice {
	line := fmt.Sprintf("  %s[\"%s\"]\n", id, label)
	if len(text) > 0 && text[len(text)-1] != '\n' {
		line = "\n" + line
	}
	return []structdoc.Splice{{Start: len(text), End: len(text), Text: line}}
}

// SpliceAddEdge appends a directed Mermaid edge at the end of text.
func SpliceAddEdge(text, from, to, label string) []structdoc.Splice {
	var line string
	if strings.TrimSpace(label) != "" {
		line = fmt.Sprintf("  %s -->|%s| %s\n", from, label, to)
	} else {
		line = fmt.Sprintf("  %s --> %s\n", from, to)
	}
	if len(text) > 0 && text[len(text)-1] != '\n' {
		line = "\n" + line
	}
	return []structdoc.Splice{{Start: len(text), End: len(text), Text: line}}
}

// SpliceRenameLabel replaces the first label occurrence for nodeID cleanly.
func SpliceRenameLabel(text, nodeID, oldLabel, newLabel string) []structdoc.Splice {
	for _, pat := range []string{
		nodeID + `["` + oldLabel + `"]`,
		nodeID + `[` + oldLabel + `]`,
		nodeID + `("` + oldLabel + `")`,
		nodeID + `(` + oldLabel + `)`,
	} {
		if idx := strings.Index(text, pat); idx >= 0 {
			repl := fmt.Sprintf(`%s["%s"]`, nodeID, newLabel)
			return []structdoc.Splice{{Start: idx, End: idx + len(pat), Text: repl}}
		}
	}
	return nil
}
