// Command o-mmd-v3 is a dual-host modal Mermaid diagram editor built on ofam.dev/ochazuke-v3.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"ofam.dev/o-mmd-v3/app"
	ochazuke "ofam.dev/ochazuke-v3"
)

const scratchMMD = `flowchart TD
  A["o-edit + o-tui"] --> B["ochazuke-v3"]
  B --> C["o-json-v3 / o-csv-v3 / o-mmd-v3"]
  B --> D["Bright ExtPage (--bright-api)"]
`

func main() {
	brightAPI := flag.Bool("bright-api", false, "serve Wave 4 Bright Extension Page JSON-RPC over stdio")
	flag.Parse()

	path := ""
	raw := scratchMMD
	if flag.NArg() > 0 {
		path = flag.Arg(0)
		b, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				raw = "flowchart TD\n  A[\"Start\"] --> B[\"End\"]\n"
			} else {
				fmt.Fprintf(os.Stderr, "o-mmd-v3: %v\n", err)
				os.Exit(1)
			}
		} else {
			raw = string(b)
		}
	} else if stat, err := os.Stdin.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
		if b, err := io.ReadAll(os.Stdin); err == nil && len(b) > 0 {
			raw = string(b)
		}
	}

	ws := app.New(path, raw)
	ctx := context.Background()
	var err error
	if *brightAPI {
		err = ochazuke.ServeBright(ctx, ws, os.Stdin, os.Stdout)
	} else {
		err = ochazuke.RunStandalone(ctx, ws, ochazuke.RunOptions{Mouse: true})
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "o-mmd-v3: %v\n", err)
		os.Exit(1)
	}
}
