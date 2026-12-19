// Command paolobietolini builds paolobietolini.com into dist/, or previews it.
package main

import (
	"fmt"
	"os"

	"github.com/paolobietolini/paolobietolini/internal/site"
)

const usage = `usage: go run . <command>

  build   write the site to dist/
  serve   preview at http://localhost:4321
`

func main() {
	var err error
	switch {
	case len(os.Args) == 2 && os.Args[1] == "build":
		err = site.Build(".", "dist", site.Options{Media: true})
	case len(os.Args) == 2 && os.Args[1] == "serve":
		err = site.Serve(".", "localhost:4321")
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
