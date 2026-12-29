# o-mmd-v3

A dual-host modal Mermaid diagram editor built on [`ofam.dev/ochazuke-v3`](https://ofam.dev/ochazuke-v3) and [`ofam.dev/o-edit`](https://ofam.dev/o-edit).

- **Standalone TTY:** `o-mmd-v3 [file.mmd]` (split Outline/Source + live Unicode diagram canvas)
- **Wave 4 Bright Native Extension Page:** `o-mmd-v3 --bright-api [file.mmd]` (emits pure JSON `CanvasOps` + node rows for Bright Inspector!)
- **Structure-driven Mermaid edits:** `a` add node, `c` connect edge, `r` rename label, `x` delete node, `D` flip direction (`TD` ↔ `LR`), `H`/`J`/`K`/`L` pan canvas, `Tab` switch views (Split / Canvas / Raw Vim), `u`/`ctrl+r` unified undo, `ctrl+s` save.

See [API.md](API.md) for the stripped-down agent-readable API reference.
