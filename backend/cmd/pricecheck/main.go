// Command pricecheck prices one of every resource variant Rubix knows against
// Azure's live retail price list and shows what the price list has wherever a
// price wasn't found, so a wrong or changed meter name can be fixed. It reads
// the public price list only: nothing is deployed and no account is needed.
//
//	make price-check                      # canadacentral, CAD
//	make price-check ARGS="-region eastus -currency USD"
//
// Exit status: 0 everything priced, 1 something wasn't, 2 the price list
// couldn't be reached.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/c-demone/rubix/backend/pricing"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pricecheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	region := fs.String("region", "canadacentral", "Azure region to price in")
	currency := fs.String("currency", "CAD", "currency: CAD or USD")
	url := fs.String("url", envOr("RUBIX_PRICE_URL", pricing.DefaultURL), "price list URL")
	limit := fs.Int("limit", 30, "most candidate prices to show per lookup")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	c := pricing.NewClient("") // memory only: always ask Azure, never an old cache
	c.BaseURL = *url
	d := pricing.CheckDiagram(*region)
	est := pricing.Run(ctx, c, d, *currency)

	fmt.Fprintf(stdout, "Price check · %s · %s · %s\n\n", *region, *currency, *url)
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "\tRESOURCE\tMONTHLY\tDETAIL\tNOTE")
	problems := 0
	for _, l := range est.Lines {
		mark, monthly := "ok", fmt.Sprintf("%.2f", l.Monthly)
		if pricing.Problem(l) {
			mark = "FAIL"
			problems++
		}
		if l.Kind != "priced" {
			monthly = l.Kind
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", mark, l.Name, monthly, l.Detail, l.Note)
	}
	tw.Flush()

	if est.Offline {
		fmt.Fprintf(stdout, "\nThe price list at %s can't be reached. Check the connection (or a proxy) and run again.\n", *url)
		return 2
	}
	if problems == 0 {
		fmt.Fprintf(stdout, "\nAll %d resources priced. Total %.2f %s a month (list prices, not a bill).\n", len(est.Lines), est.Monthly, *currency)
		return 0
	}

	fmt.Fprintf(stdout, "\n%d of %d resources weren't fully priced. What the price list has for each:\n", problems, len(est.Lines))
	byID := map[string]int{}
	for i, r := range d.Resources {
		byID[r.ID] = i
	}
	// Resources that share a lookup (the three firewall tiers) share its answer.
	type ask struct {
		lk    pricing.Lookup
		names []string
	}
	var asks []*ask
	byFilter := map[string]*ask{}
	for _, l := range est.Lines {
		if !pricing.Problem(l) {
			continue
		}
		for _, lk := range pricing.Lookups(d.Resources[byID[l.Resource]], *region) {
			a := byFilter[lk.Filter]
			if a == nil {
				a = &ask{lk: lk}
				byFilter[lk.Filter] = a
				asks = append(asks, a)
			}
			a.names = append(a.names, l.Name)
		}
	}
	for _, a := range asks {
		cands, used, err := pricing.Find(ctx, c, *currency, *region, a.lk, *limit)
		fmt.Fprintf(stdout, "\n── %s (for %s)\n   $filter=%s\n", a.lk.What, strings.Join(a.names, ", "), used)
		switch {
		case err != nil:
			fmt.Fprintf(stdout, "   query failed: %v\n", err)
		case len(cands) == 0:
			fmt.Fprintln(stdout, "   nothing: the service or product name may be wrong, or it isn't sold in this region")
		default:
			tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "   SERVICE\tPRODUCT\tSKU\tMETER\tUNIT\tPRICE\tREGION")
			for _, k := range cands {
				fmt.Fprintf(tw, "   %s\t%s\t%s\t%s\t%s\t%g\t%s\n", k.ServiceName, k.ProductName, k.SkuName, k.MeterName, k.Unit, k.UnitPrice, k.Region)
			}
			tw.Flush()
		}
	}
	fmt.Fprintln(stdout, "\nFix the names in backend/pricing/estimate.go (and the fixture in pricing_test.go), then run again.")
	return 1
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}
