package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"ofam.dev/o-mmd-v3/app"
	ochazuke "ofam.dev/ochazuke-v3"
)

const sampleMMD = `flowchart TD
  A["Client"] --> B["Ochazuke v3"]
  B --> C["Bright ExtPage"]
`

func TestMermaidFlipAddConnectAndCanvasOpsBrightAPI(t *testing.T) {
	w := app.New("arch.mmd", sampleMMD)
	if len(w.Layout().Boxes) != 3 || len(w.Layout().Ops.Lines) != 2 {
		t.Fatalf("expected 3 boxes and 2 edge lines, got %d boxes / %d lines", len(w.Layout().Boxes), len(w.Layout().Ops.Lines))
	}

	// Flip TD -> LR via D, then undo via u restores exact original text!
	ochazuke.Drive(w, ochazuke.Size{W: 90, H: 20}, ochazuke.TermKey{Name: "D"})
	if !strings.HasPrefix(w.Text(), "flowchart LR") {
		t.Fatalf("expected flowchart LR after D, got:\n%s", w.Text())
	}
	ochazuke.Drive(w, ochazuke.Size{W: 90, H: 20}, ochazuke.TermKey{Name: "u"})
	if w.Text() != sampleMMD {
		t.Fatalf("undo did not restore original Mermaid:\n%s", w.Text())
	}

	// Wave 4 ServeBright JSON-RPC: add node + connect edge + read JSON CanvasOps!
	in := strings.NewReader(strings.Join([]string{
		`{"id":1,"method":"page.do","params":{"action":"node.add","args":{"id":"D","label":"o-json-v3"}}}`,
		`{"id":2,"method":"page.do","params":{"action":"edge.add","args":{"from":"C","to":"D"}}}`,
		`{"id":3,"method":"page.read"}`,
		`{"id":4,"method":"page.do","params":{"action":"app.quit"}}`,
	}, "\n") + "\n")
	var out bytes.Buffer
	if err := ochazuke.ServeBright(context.Background(), app.New("arch.mmd", sampleMMD), in, &out); err != nil {
		t.Fatalf("ServeBright: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var resp struct {
		Data ochazuke.ReadResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Data.Rows) != 4 || len(resp.Data.Canvases["mermaid"].Lines) != 3 {
		t.Fatalf("expected 4 nodes & 3 CanvasOps lines, got %d rows / %+v", len(resp.Data.Rows), resp.Data.Canvases)
	}
}
