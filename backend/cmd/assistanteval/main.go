// Command assistanteval runs the assistant's eval set against a real model:
// each request must end in a proposal that passes Rubix's checks. It costs
// tokens, so it isn't run in CI (CI runs the same set against a scripted
// model).
//
//	RUBIX_EVAL_KEY=sk-... go run ./cmd/assistanteval -provider anthropic [-model …] [-case web-app]
//	go run ./cmd/assistanteval -provider local -base-url http://localhost:11434/v1 -model llama3.1
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/assistant/eval"
)

func main() {
	provider := flag.String("provider", "anthropic", "anthropic, openai, gemini, copilot or local")
	model := flag.String("model", "", "model id (the provider's default when empty)")
	base := flag.String("base-url", "", "local models only: the server's address")
	only := flag.String("case", "", "run one case by name")
	verbose := flag.Bool("v", false, "print each reply")
	flag.Parse()

	p, err := assistant.New(assistant.Config{Provider: *provider, Model: *model, BaseURL: *base, Key: os.Getenv("RUBIX_EVAL_KEY")})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "case\tresult\tdrafts sent back\tturns\ttokens in/out\ttime\tproblems")
	failed := 0
	for _, c := range eval.Cases {
		if *only != "" && c.Name != *only {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		start := time.Now()
		r := eval.Run(ctx, p, c)
		cancel()
		res := "pass"
		if !r.Passed {
			res, failed = "FAIL", failed+1
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%d/%d\t%s\t%s\n", c.Name, res, r.Drafts, r.Rounds, r.Tokens.Input, r.Tokens.Output,
			time.Since(start).Round(time.Second), strings.Join(r.Problems, "; "))
		if *verbose {
			w.Flush()
			fmt.Printf("\n--- %s ---\n%s\n\n", c.Name, r.Reply)
		}
	}
	w.Flush()
	if failed > 0 {
		os.Exit(1)
	}
}
