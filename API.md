# ofam.dev/o-mmd-v3 — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/o-mmd-v3/app` (`package app`)

Package app implements the dual-host o-mmd-v3 Mermaid diagram editor on ofam.dev/ochazuke-v3.

### Types
#### `type Workspace`
Workspace is the strictly encapsulated dual-host o-mmd-v3 Mermaid editor.
```go
type Workspace struct {
	// contains filtered or unexported fields
}
```
- `func New(path, raw string) *Workspace` — New creates a Workspace from an optional file path and Mermaid source text.
- `func (w *Workspace) Do(req ochazuke.ActionRequest) ochazuke.ActionResult` — Do implements ochazuke.App.
- `func (w *Workspace) Facts() ochazuke.Facts` — Facts implements ochazuke.App.
- `func (w *Workspace) HandleKey(k ochazuke.TermKey) ochazuke.ActionResult` — HandleKey implements ochazuke.App.
- `func (w *Workspace) Layout() diagram.Layout` — Layout returns the latest computed diagram.Layout (including JSON CanvasOps).
- `func (w *Workspace) Read(params ochazuke.ReadParams) ochazuke.ReadResult` — Read implements ochazuke.App (emitting both Inspector node rows AND JSON CanvasOps for Wave 4 Bright API!).
- `func (w *Workspace) Spec() ochazuke.PageSpec` — Spec implements ochazuke.App.
- `func (w *Workspace) Text() string` — Text returns the exact current Mermaid source text.


## `ofam.dev/o-mmd-v3/diagram` (`package diagram`)

Package diagram parses Mermaid flowcharts into typed nodes/edges, computes deterministic layered 2D box layouts, emits pure JSON CanvasOps (for Wave 4 Bright Extension Pages), a...

### Functions
- `func SpliceAddEdge(text, from, to, label string) []structdoc.Splice` — SpliceAddEdge appends a directed Mermaid edge at the end of text.
- `func SpliceAddNode(text, id, label string) []structdoc.Splice` — SpliceAddNode appends a new Mermaid node declaration at the end of text.
- `func SpliceFlipDirection(text string, g *Graph) []structdoc.Splice` — SpliceFlipDirection returns a format-preserving splice flipping TD <-> LR.
- `func SpliceRenameLabel(text, nodeID, oldLabel, newLabel string) []structdoc.Splice` — SpliceRenameLabel replaces the first label occurrence for nodeID cleanly.

### Types
#### `type Edge`
Edge is one directed connection between two Mermaid nodes.
```go
type Edge struct {
	From	string	`json:"from"`
	To	string	`json:"to"`
	Label	string	`json:"label,omitempty"`
	Dashed	bool	`json:"dashed,omitempty"`
	Line	int	`json:"line"`
}
```

#### `type Graph`
Graph is a parsed Mermaid flowchart/graph.
```go
type Graph struct {
	Header		string	`json:"header"`
	Direction	string	`json:"direction"`
	HeaderOff	int	`json:"-"`
	Nodes		[]Node	`json:"nodes"`
	Edges		[]Edge	`json:"edges"`
}
```
- `func Parse(text string) *Graph` — Parse reads Mermaid flowchart/graph text into a Graph.

#### `type Layout`
Layout holds positioned boxes and the equivalent pure JSON CanvasOps.
```go
type Layout struct {
	Boxes	[]PlacedNode
	Ops	views.CanvasOps
	Width	int
	Height	int
}
```
- `func ComputeLayout(g *Graph) Layout` — ComputeLayout places all nodes in topological layers and emits pure JSON views.CanvasOps.

#### `type Node`
Node is one parsed Mermaid diagram node.
```go
type Node struct {
	ID	string	`json:"id"`
	Label	string	`json:"label"`
	Shape	Shape	`json:"shape"`
	Line	int	`json:"line"`
}
```

#### `type PlacedNode`
PlacedNode is a laid-out box on the 2D Unicode canvas.
```go
type PlacedNode struct {
	Node	Node
	X, Y	int
	W, H	int
}
```

#### `type Shape`
Shape identifies the visual box shape of a Mermaid node.
```go
type Shape string
```

