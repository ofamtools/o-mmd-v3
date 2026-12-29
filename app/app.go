// Package app implements the dual-host o-mmd-v3 Mermaid diagram editor on ofam.dev/ochazuke-v3.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ofam.dev/o-mmd-v3/diagram"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
	ochazuke "ofam.dev/ochazuke-v3"
)

type paneMode uint8

const (
	modeSplit paneMode = iota
	modeCanvas
	modeVim
)

type promptKind uint8

const (
	promptNone promptKind = iota
	promptAddNode
	promptConnect
	promptRename
)

// Workspace is the strictly encapsulated dual-host o-mmd-v3 Mermaid editor.
type Workspace struct {
	path      string
	ed        *ochazuke.Editor
	graph     *diagram.Graph
	layout    diagram.Layout
	mode      paneMode
	focusNode int
	panX      int
	panY      int
	prompt    promptKind
	promptBuf *ochazuke.Buffer
	status    string
}

// New creates a Workspace from an optional file path and Mermaid source text.
func New(path, raw string) *Workspace {
	w := &Workspace{
		path:   path,
		ed:     ochazuke.NewEditor(raw, ochazuke.EditorOptions{KeepIndent: true}),
		mode:   modeSplit,
		status: "j/k: node · a: add node · c: connect · r: rename · D: TD/LR · H/J/K/L: pan · Tab: Split/Canvas/Vim · u: undo",
	}
	w.reparse()
	return w
}

// Text returns the exact current Mermaid source text.
func (w *Workspace) Text() string { return w.ed.Text() }

// Layout returns the latest computed diagram.Layout (including JSON CanvasOps).
func (w *Workspace) Layout() diagram.Layout { return w.layout }

func (w *Workspace) reparse() {
	w.graph = diagram.Parse(w.ed.Text())
	w.layout = diagram.ComputeLayout(w.graph)
	if len(w.graph.Nodes) > 0 {
		w.focusNode = max(0, min(w.focusNode, len(w.graph.Nodes)-1))
	} else {
		w.focusNode = 0
	}
}

// Spec implements ochazuke.App.
func (w *Workspace) Spec() ochazuke.PageSpec {
	title := "o-mmd-v3"
	if w.path != "" {
		title += " · " + filepath.Base(w.path)
	}
	return ochazuke.PageSpec{
		ID:       "o-mmd-v3",
		Title:    title,
		Arrange:  "outline",
		Canvases: []string{"mermaid"},
		Bindings: []ochazuke.Binding{
			{ID: "mode.cycle", Key: "tab", Mode: "normal", When: "!vim", Action: "mode.cycle", Label: "Split / Canvas / Vim"},
			{ID: "file.save", Key: "ctrl+s", Mode: "global", Action: "file.save", Label: "Save"},
			{ID: "app.quit", Key: "q", Mode: "normal", When: "!vim", Action: "app.quit", Label: "Quit"},
			{ID: "nav.down", Key: "j", Mode: "normal", When: "!vim", Action: "nav.down", Label: "Next node"},
			{ID: "nav.up", Key: "k", Mode: "normal", When: "!vim", Action: "nav.up", Label: "Prev node"},
			{ID: "dir.flip", Key: "D", Mode: "normal", When: "!vim", Action: "dir.flip", Label: "Flip TD/LR"},
			{ID: "node.add", Key: "a", Mode: "normal", When: "!vim", Action: "node.add", Label: "Add node"},
			{ID: "edge.add", Key: "c", Mode: "normal", When: "!vim", Action: "edge.add", Label: "Connect edge"},
			{ID: "node.rename", Key: "r", Mode: "normal", When: "!vim", Action: "node.rename", Label: "Rename label"},
			{ID: "pan.left", Key: "H", Mode: "normal", When: "!vim", Action: "pan.left", Label: "Pan left"},
			{ID: "pan.down", Key: "J", Mode: "normal", When: "!vim", Action: "pan.down", Label: "Pan down"},
			{ID: "pan.up", Key: "K", Mode: "normal", When: "!vim", Action: "pan.up", Label: "Pan up"},
			{ID: "pan.right", Key: "L", Mode: "normal", When: "!vim", Action: "pan.right", Label: "Pan right"},
			{ID: "edit.undo", Key: "u", Mode: "normal", When: "!vim", Action: "edit.undo", Label: "Undo"},
			{ID: "edit.redo", Key: "ctrl+r", Mode: "normal", When: "!vim", Action: "edit.redo", Label: "Redo"},
		},
	}
}

// Facts implements ochazuke.App.
func (w *Workspace) Facts() ochazuke.Facts {
	major := "normal"
	if w.prompt != promptNone || w.mode == modeVim {
		major = "insert"
	}
	return ochazuke.Facts{
		MajorMode:  major,
		MinorModes: []string{"minor.tool.mermaid"},
		Page:       "o-mmd-v3",
		Flags: map[string]bool{
			"vim": w.mode == modeVim,
		},
	}
}

// Read implements ochazuke.App (emitting both Inspector node rows AND JSON CanvasOps for Wave 4 Bright API!).
func (w *Workspace) Read(params ochazuke.ReadParams) ochazuke.ReadResult {
	var rows []ochazuke.Row
	focusedID := ""
	if w.graph != nil {
		for i, n := range w.graph.Nodes {
			if i == w.focusNode {
				focusedID = n.ID
			}
			rows = append(rows, ochazuke.Row{
				ID:     n.ID,
				Kind:   "mermaid_node",
				Title:  fmt.Sprintf("%s [%s]", n.ID, n.Label),
				Badges: []string{string(n.Shape)},
				Props: map[string]any{
					"id":        n.ID,
					"label":     n.Label,
					"shape":     string(n.Shape),
					"direction": w.graph.Direction,
					"line":      n.Line + 1,
				},
			})
		}
	}
	mode := "split"
	switch w.mode {
	case modeCanvas:
		mode = "canvas"
	case modeVim:
		mode = "vim:" + string(w.ed.Mode())
	}
	return ochazuke.ReadResult{
		Rows:       rows,
		FocusedID:  focusedID,
		Total:      len(rows),
		Canvases:   map[string]ochazuke.CanvasOps{"mermaid": w.layout.Ops},
		Mode:       mode,
		Status:     w.status,
		CustomDraw: w.draw,
	}
}

// Do implements ochazuke.App.
func (w *Workspace) Do(req ochazuke.ActionRequest) ochazuke.ActionResult {
	switch req.Action {
	case "app.quit":
		return ochazuke.ActionResult{Quit: true}
	case "mode.cycle":
		w.mode = (w.mode + 1) % 3
	case "file.save":
		return w.saveFile()
	case "nav.down":
		if w.graph != nil && w.focusNode < len(w.graph.Nodes)-1 {
			w.focusNode++
		}
	case "nav.up":
		if w.focusNode > 0 {
			w.focusNode--
		}
	case "dir.flip":
		if sp := diagram.SpliceFlipDirection(w.ed.Text(), w.graph); len(sp) > 0 {
			ochazuke.ApplySplices(w.ed, sp)
			w.reparse()
			w.status = "Flipped direction to " + w.graph.Direction
		}
	case "node.add":
		if id, ok := req.Args["id"].(string); ok && id != "" {
			label, _ := req.Args["label"].(string)
			if label == "" {
				label = id
			}
			ochazuke.ApplySplices(w.ed, diagram.SpliceAddNode(w.ed.Text(), id, label))
			w.reparse()
			w.status = "Added node " + id
			return ochazuke.ActionResult{Dirty: true, Status: w.status}
		}
		w.prompt = promptAddNode
		w.promptBuf = ochazuke.NewBuffer("NewNode=New Label")
		w.status = "Add node as ID=Label:"
	case "edge.add":
		if from, ok := req.Args["from"].(string); ok && from != "" {
			to, _ := req.Args["to"].(string)
			lbl, _ := req.Args["label"].(string)
			if to != "" {
				ochazuke.ApplySplices(w.ed, diagram.SpliceAddEdge(w.ed.Text(), from, to, lbl))
				w.reparse()
				w.status = fmt.Sprintf("Connected %s --> %s", from, to)
				return ochazuke.ActionResult{Dirty: true, Status: w.status}
			}
		}
		prefix := "A->B"
		if w.graph != nil && w.focusNode < len(w.graph.Nodes) {
			prefix = w.graph.Nodes[w.focusNode].ID + "->"
		}
		w.prompt = promptConnect
		w.promptBuf = ochazuke.NewBuffer(prefix)
		w.status = "Connect edge as From->To[:label]:"
	case "node.rename":
		if w.graph == nil || w.focusNode >= len(w.graph.Nodes) {
			return ochazuke.ActionResult{}
		}
		n := w.graph.Nodes[w.focusNode]
		w.prompt = promptRename
		w.promptBuf = ochazuke.NewBuffer(n.Label)
		w.status = "Rename " + n.ID + " label:"
	case "pan.left":
		w.panX = max(0, w.panX-4)
	case "pan.right":
		w.panX += 4
	case "pan.up":
		w.panY = max(0, w.panY-2)
	case "pan.down":
		w.panY += 2
	case "edit.undo":
		w.ed.Press(ochazuke.Key{Name: "u"})
		w.reparse()
		w.status = "Undone"
	case "edit.redo":
		w.ed.Press(ochazuke.Key{Name: "ctrl+r"})
		w.reparse()
		w.status = "Redone"
	}
	return ochazuke.ActionResult{Dirty: true, Status: w.status}
}

func (w *Workspace) saveFile() ochazuke.ActionResult {
	if w.path == "" {
		w.status = "Scratch buffer: pass a file path to save"
		return ochazuke.ActionResult{Status: w.status}
	}
	tmp := w.path + ".o-mmd-tmp"
	if err := os.WriteFile(tmp, []byte(w.ed.Text()), 0o644); err != nil {
		w.status = "Save error: " + err.Error()
		return ochazuke.ActionResult{Status: w.status}
	}
	if err := os.Rename(tmp, w.path); err != nil {
		_ = os.Remove(tmp)
		w.status = "Save error: " + err.Error()
		return ochazuke.ActionResult{Status: w.status}
	}
	w.status = "Saved " + w.path
	return ochazuke.ActionResult{Status: w.status}
}

// HandleKey implements ochazuke.App.
func (w *Workspace) HandleKey(k ochazuke.TermKey) ochazuke.ActionResult {
	if w.prompt != promptNone {
		switch k.Name {
		case "esc":
			w.prompt = promptNone
		case "enter":
			val := strings.TrimSpace(w.promptBuf.String())
			switch w.prompt {
			case promptAddNode:
				id, lbl, ok := strings.Cut(val, "=")
				id = strings.TrimSpace(id)
				lbl = strings.TrimSpace(lbl)
				if !ok || lbl == "" {
					lbl = id
				}
				if id != "" {
					ochazuke.ApplySplices(w.ed, diagram.SpliceAddNode(w.ed.Text(), id, lbl))
					w.reparse()
					w.status = "Added node " + id
				}
			case promptConnect:
				from, rest, ok := strings.Cut(val, "->")
				if ok {
					to, lbl, _ := strings.Cut(rest, ":")
					from, to = strings.TrimSpace(from), strings.TrimSpace(to)
					if from != "" && to != "" {
						ochazuke.ApplySplices(w.ed, diagram.SpliceAddEdge(w.ed.Text(), from, to, strings.TrimSpace(lbl)))
						w.reparse()
						w.status = fmt.Sprintf("Connected %s --> %s", from, to)
					}
				}
			case promptRename:
				if w.graph != nil && w.focusNode < len(w.graph.Nodes) && val != "" {
					n := w.graph.Nodes[w.focusNode]
					if sp := diagram.SpliceRenameLabel(w.ed.Text(), n.ID, n.Label, val); len(sp) > 0 {
						ochazuke.ApplySplices(w.ed, sp)
						w.reparse()
						w.status = "Renamed " + n.ID
					}
				}
			}
			w.prompt = promptNone
		default:
			if !w.promptBuf.HandleReadline(k) && k.Rune != 0 {
				w.promptBuf.TypeRune(k.Rune)
			}
		}
		return ochazuke.ActionResult{Dirty: true}
	}
	if w.mode == modeVim {
		if k.Name == "tab" && string(w.ed.Mode()) == "normal" {
			w.reparse()
			w.mode = modeSplit
			return ochazuke.ActionResult{Dirty: true}
		}
		out := w.ed.Press(ochazuke.ToModalKey(k))
		w.reparse()
		for _, ev := range out.Events {
			if string(ev.Kind) == "quit" {
				return ochazuke.ActionResult{Quit: true}
			}
			if string(ev.Kind) == "write" {
				return w.saveFile()
			}
		}
		return ochazuke.ActionResult{Dirty: true}
	}
	return ochazuke.ActionResult{}
}

func (w *Workspace) draw(s *ochazuke.Screen) {
	pal := ochazuke.DefaultPalette()
	sw, sh := s.Size()
	s.BeginFrame(pal.Bg)

	s.FillRect(screen.Rect{W: sw, H: 1}, ' ', vt.ColorDefault, pal.Surface, 0)
	dir := "TD"
	nCount, eCount := 0, 0
	if w.graph != nil {
		dir, nCount, eCount = w.graph.Direction, len(w.graph.Nodes), len(w.graph.Edges)
	}
	x := s.DrawBadge(1, 0, sw, "MERMAID "+dir, pal.Bg, pal.Accent, true)
	s.DrawTruncated(x+1, 0, max(10, sw-x-2), fmt.Sprintf("%d nodes · %d edges · Tab: Split/Canvas/Vim", nCount, eCount), pal.Text, pal.Surface, vt.AttrBold)

	bodyH := max(1, sh-2)
	switch w.mode {
	case modeVim:
		lines := ochazuke.EditorLines(w.ed, bodyH, 2)
		top := w.ed.Top()
		for i, ln := range lines {
			s.DrawTruncated(1, 1+i, sw-2, fmt.Sprintf("%3d │ %s", top+i+1, ln), pal.Text, pal.Bg, 0)
		}
	case modeCanvas:
		w.drawCanvas(s, 0, 1, sw, bodyH, pal)
	default:
		leftW := max(24, min(34, sw/3))
		w.drawOutline(s, 0, 1, leftW, bodyH, pal)
		for y := 1; y < 1+bodyH; y++ {
			s.DrawText(leftW, y, 1, "│", pal.Border, pal.Bg, 0)
		}
		w.drawCanvas(s, leftW+1, 1, max(10, sw-leftW-1), bodyH, pal)
	}

	footY := sh - 1
	s.FillRect(screen.Rect{Y: footY, W: sw, H: 1}, ' ', vt.ColorDefault, pal.Surface, 0)
	if w.prompt != promptNone {
		s.DrawTruncated(1, footY, sw-2, "EDIT: "+w.promptBuf.String()+"▏", pal.Focus, pal.Surface, vt.AttrBold)
	} else {
		s.DrawTruncated(1, footY, sw-2, w.status, pal.TextDim, pal.Surface, 0)
	}
}

func (w *Workspace) drawOutline(s *ochazuke.Screen, x, y, width, height int, pal ochazuke.Palette) {
	s.DrawTruncated(x+1, y, width-2, "NODES & EDGES", pal.Focus, pal.Bg, vt.AttrBold)
	if w.graph == nil {
		return
	}
	for i, n := range w.graph.Nodes {
		if i >= height-1 {
			break
		}
		ry := y + 1 + i
		bg, fg := pal.Bg, pal.Text
		if i == w.focusNode {
			bg, fg = pal.FocusBg, pal.Focus
			s.FillRect(screen.Rect{X: x, Y: ry, W: width, H: 1}, ' ', vt.ColorDefault, bg, 0)
		}
		s.DrawTruncated(x+1, ry, width-2, fmt.Sprintf("%s  %s", n.ID, n.Label), fg, bg, 0)
	}
}

func (w *Workspace) drawCanvas(s *ochazuke.Screen, x, y, width, height int, pal ochazuke.Palette) {
	// Draw connectors first from CanvasOps.Lines
	for _, ln := range w.layout.Ops.Lines {
		drawConnector(s, x, y, width, height, ln.X1-w.panX, ln.Y1-w.panY, ln.X2-w.panX, ln.Y2-w.panY, pal.Muted, pal.Bg)
	}
	// Draw node boxes
	focusedID := ""
	if w.graph != nil && w.focusNode < len(w.graph.Nodes) {
		focusedID = w.graph.Nodes[w.focusNode].ID
	}
	for _, b := range w.layout.Boxes {
		bx := x + b.X - w.panX
		by := y + b.Y - w.panY
		if bx+b.W <= x || bx >= x+width || by+b.H <= y || by >= y+height {
			continue
		}
		borderFG, fillBG, txtFG := pal.Accent, pal.Surface, pal.Text
		if b.Node.ID == focusedID {
			borderFG, fillBG, txtFG = pal.Focus, pal.FocusBg, pal.Focus
		}
		rect := screen.Rect{
			X: max(x, bx),
			Y: max(y, by),
			W: min(bx+b.W, x+width) - max(x, bx),
			H: min(by+b.H, y+height) - max(y, by),
		}
		if rect.W >= 4 && rect.H >= 3 {
			s.DrawBox(rect, borderFG, fillBG, true)
			s.DrawTruncated(rect.X+2, rect.Y+1, rect.W-4, b.Node.Label, txtFG, fillBG, vt.AttrBold)
		}
	}
}

func drawConnector(s *ochazuke.Screen, ox, oy, w, h, x1, y1, x2, y2 int, fg, bg vt.Color) {
	put := func(gx, gy int, ch string) {
		if gx >= 0 && gx < w && gy >= 0 && gy < h {
			s.DrawText(ox+gx, oy+gy, 1, ch, fg, bg, 0)
		}
	}
	midY := (y1 + y2) / 2
	// Vertical down/up from (x1, y1) to midY
	stepY := 1
	if midY < y1 {
		stepY = -1
	}
	for cy := y1; cy != midY; cy += stepY {
		put(x1, cy, "│")
	}
	// Horizontal from x1 to x2 at midY
	stepX := 1
	if x2 < x1 {
		stepX = -1
	}
	for cx := x1; cx != x2; cx += stepX {
		put(cx, midY, "─")
	}
	// Vertical from midY to y2
	stepY = 1
	if y2 < midY {
		stepY = -1
	}
	for cy := midY; cy != y2; cy += stepY {
		put(x2, cy, "│")
	}
	if y2 > y1 {
		put(x2, y2, "▼")
	} else if x2 > x1 {
		put(x2, y2, "▶")
	} else {
		put(x2, y2, "●")
	}
}
