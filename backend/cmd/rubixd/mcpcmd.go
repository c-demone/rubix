package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/rules"
)

// mcpCmd serves the MCP tools on stdin and stdout until the agent closes
// them: `rubixd mcp`. Review uses the same rule packs as the app (the
// installed ones in the data folder, and the institution folder). Logs go
// to stderr, since stdout carries the protocol.
func mcpCmd(args []string, in io.Reader, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(errOut)
	data := fs.String("data-dir", defaultDir(), "Rubix's data folder (for installed rule packs)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	packs := &rules.Packs{Dir: filepath.Join(*data, "packs"), Institution: institutionPacks()}
	s := &mcp.Server{Version: version, App: &mcp.App{DataDir: *data}, Reviewer: func(d *ir.Diagram) review.Report {
		sources := []review.Source{rules.Exposure, rules.RequiredTags}
		if e, err := packs.Engine(); err == nil && e != nil {
			sources = append([]review.Source{e.Source()}, sources...)
		} else if err != nil {
			fmt.Fprintf(errOut, "rule packs: %v\n", err)
		}
		return review.Run(d, sources...)
	}}
	if err := s.Serve(in, out); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
