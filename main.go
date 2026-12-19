// Command paolobietolini builds the website.
package main

import (
	"fmt"
	"os"

	"github.com/paolobietolini/paolobietolini/internal/site"
)

func main() {
	out := "dist"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := site.Build(".", out, site.Options{Media: true}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
