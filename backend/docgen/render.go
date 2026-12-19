package docgen

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	_ "image/png" // DecodeConfig for the picture's size
	"io"
	"strings"
	"time"
)

// Block is one piece of the document: what every format renders.
type Block struct {
	Kind  string     // title, h1, h2, p, bullet, table, image, note
	Text  string     // title, headings, p, bullet, note
	Head  []string   // table
	Rows  [][]string // table
	Width []int      // table: relative column widths
}

func money(cur string, v float64) string { return fmt.Sprintf("%s %s", cur, commas2(v)) }

func commas2(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	whole, frac := s[:len(s)-3], s[len(s)-3:]
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return whole + frac
}

// prose turns a section's text into paragraphs and bullets.
func prose(text string) []Block {
	var out []Block
	for _, para := range strings.Split(text, "\n\n") {
		var lines []string
		for _, l := range strings.Split(para, "\n") {
			t := strings.TrimSpace(l)
			if b, ok := strings.CutPrefix(t, "- "); ok {
				if len(lines) > 0 {
					out = append(out, Block{Kind: "p", Text: strings.Join(lines, " ")})
					lines = nil
				}
				out = append(out, Block{Kind: "bullet", Text: b})
			} else if t != "" {
				lines = append(lines, t)
			}
		}
		if len(lines) > 0 {
			out = append(out, Block{Kind: "p", Text: strings.Join(lines, " ")})
		}
	}
	return out
}

func facts(fs []Fact) Block {
	b := Block{Kind: "table", Head: []string{"", ""}, Width: []int{2, 5}}
	for _, f := range fs {
		b.Rows = append(b.Rows, []string{f.Label, f.Value})
	}
	return b
}

// Blocks lays the document out. withImage puts the diagram's picture after
// the overview.
func (d Doc) Blocks(withImage bool) []Block {
	f := d.Facts
	out := []Block{{Kind: "title", Text: f.Name + ": design"}}
	sub := []string{f.Region, f.Environment}
	if f.Target != "" {
		sub = append(sub, f.Target)
	}
	out = append(out, Block{Kind: "note", Text: strings.Join(sub, " · ") + " · written by Rubix on " + f.Generated.Format("2 January 2006")})

	out = append(out, Block{Kind: "h1", Text: "Overview"})
	out = append(out, prose(d.Prose["overview"])...)
	if withImage {
		out = append(out, Block{Kind: "image", Text: "The diagram, as drawn in Rubix"})
	}
	cats := Block{Kind: "table", Head: []string{"Category", "Resources"}, Width: []int{3, 1}}
	for _, c := range f.Categories {
		cats.Rows = append(cats.Rows, []string{c.Name, fmt.Sprint(c.Count)})
	}
	cats.Rows = append(cats.Rows, []string{"Total", fmt.Sprint(len(f.Resources))})
	out = append(out, cats)

	out = append(out, Block{Kind: "h1", Text: "Architecture"})
	out = append(out, prose(d.Prose["architecture"])...)
	out = append(out, Block{Kind: "h2", Text: "Resources"})
	res := Block{Kind: "table", Head: []string{"Name", "Type", "In", "Settings"}, Width: []int{3, 3, 3, 4}}
	for _, r := range f.Resources {
		res.Rows = append(res.Rows, []string{r.Name, r.Type, r.In, r.Detail})
	}
	out = append(out, res)

	out = append(out, Block{Kind: "h1", Text: "Network flows"})
	out = append(out, prose(d.Prose["network"])...)
	if len(f.Networks) > 0 {
		out = append(out, Block{Kind: "h2", Text: "Networks and subnets"})
		t := Block{Kind: "table", Head: []string{"Network", "Subnet", "Address range", "NSG", "Outbound"}, Width: []int{3, 3, 3, 3, 3}}
		for _, n := range f.Networks {
			row := []string{n.Name, "", n.CIDR, "", ""}
			if len(n.Peered) > 0 {
				row[4] = "peered with " + strings.Join(n.Peered, ", ")
			}
			t.Rows = append(t.Rows, row)
			for _, s := range n.Subnets {
				eg := s.Egress
				if s.Routes != "" {
					eg = strings.TrimPrefix(strings.Join([]string{eg, "routes: " + s.Routes}, "; "), "; ")
				}
				t.Rows = append(t.Rows, []string{"", s.Name, s.CIDR, s.NSG, eg})
			}
		}
		out = append(out, t)
	}
	out = append(out, Block{Kind: "h2", Text: "From the internet"})
	if len(f.Inbound) == 0 {
		out = append(out, Block{Kind: "p", Text: "Nothing in the design is reachable from the internet."})
	} else {
		t := Block{Kind: "table", Head: []string{"Reaches", "Through", "Ports", "Opened by"}, Width: []int{3, 3, 2, 4}}
		for _, in := range f.Inbound {
			t.Rows = append(t.Rows, []string{in.To, in.Via, in.Ports, in.Rule})
		}
		out = append(out, t)
	}
	if len(f.Internal) > 0 {
		out = append(out, Block{Kind: "h2", Text: "Between resources"})
		t := Block{Kind: "table", Head: []string{"From", "To", "What"}, Width: []int{3, 3, 4}}
		for _, l := range f.Internal {
			t.Rows = append(t.Rows, []string{l.From, l.To, l.What})
		}
		out = append(out, t)
	}
	if len(f.Rules) > 0 {
		out = append(out, Block{Kind: "h2", Text: "NSG rules"})
		t := Block{Kind: "table", Head: []string{"NSG", "Rule", "In/out", "Protocol", "Ports", "Source", "Action"}, Width: []int{3, 3, 1, 2, 2, 3, 2}}
		for _, r := range f.Rules {
			t.Rows = append(t.Rows, []string{r.NSG, r.Name, r.Direction, r.Protocol, r.Ports, r.Source, r.Action})
		}
		out = append(out, t)
	}

	out = append(out, Block{Kind: "h1", Text: "Security posture"})
	out = append(out, prose(d.Prose["security"])...)
	out = append(out, facts(f.Posture))
	rv := f.Review
	if !rv.Valid {
		out = append(out, Block{Kind: "p", Text: fmt.Sprintf("The diagram has %d validation problems, so Review didn't run. Fix them in Rubix and write the document again.", len(rv.Issues))})
	} else {
		out = append(out, Block{Kind: "h2", Text: "Review"})
		out = append(out, Block{Kind: "p", Text: fmt.Sprintf("Errors: %d · warnings: %d · notes: %d.", rv.Errors, rv.Warnings, rv.Notes)})
		if len(rv.Findings) > 0 {
			t := Block{Kind: "table", Head: []string{"Severity", "Resource", "Finding", "Rule"}, Width: []int{2, 3, 6, 3}}
			for _, x := range rv.Findings {
				t.Rows = append(t.Rows, []string{x.Severity, x.Resource, x.Message, x.Rule})
			}
			out = append(out, t)
		}
	}

	out = append(out, Block{Kind: "h1", Text: "Cost"})
	if c := f.Cost; c != nil {
		out = append(out, prose(d.Prose["cost"])...)
		sum := []Fact{{"Monthly estimate", money(c.Currency, c.Monthly)}}
		if c.Budget > 0 {
			sum = append(sum, Fact{"Budget", money(c.Currency, c.Budget)})
		}
		if c.Usage > 0 {
			sum = append(sum, Fact{"Billed by use, not in the total", fmt.Sprint(c.Usage)})
		}
		if c.Missing > 0 {
			sum = append(sum, Fact{"Without a price", fmt.Sprintf("%d%s", c.Missing, map[bool]string{true: " (Azure's price list couldn't be reached)", false: ""}[c.Offline])})
		}
		out = append(out, facts(sum))
		if len(c.Lines) > 0 {
			t := Block{Kind: "table", Head: []string{"Resource", "Priced as", "Monthly"}, Width: []int{3, 5, 2}}
			for _, l := range c.Lines {
				t.Rows = append(t.Rows, []string{l.Name, l.Detail, money(c.Currency, l.Monthly)})
			}
			out = append(out, t)
		}
		out = append(out, Block{Kind: "note", Text: "Pay-as-you-go retail prices for the region, before reservations, savings plans or discounts."})
	} else {
		out = append(out, Block{Kind: "p", Text: "Cost estimates are off in this Rubix."})
	}

	out = append(out, Block{Kind: "h1", Text: "Deploy and operate"})
	out = append(out, prose(d.Prose["operate"])...)
	out = append(out, facts(f.Operate))
	if len(f.Inputs) > 0 {
		out = append(out, Block{Kind: "h2", Text: "Inputs to fill in"})
		for _, in := range f.Inputs {
			out = append(out, Block{Kind: "bullet", Text: in})
		}
	}
	if d.Writer == "demo" {
		out = append(out, Block{Kind: "note", Text: "Prose written by Rubix's demo writer. Every number in this document comes from Rubix."})
	} else {
		out = append(out, Block{Kind: "note", Text: "Prose written by the Assistant's model; every number in this document comes from Rubix."})
	}
	return out
}

// Markdown renders the document. image is the picture's file name ("" for none).
func (d Doc) Markdown(image string) string {
	var b strings.Builder
	cell := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
	for _, x := range d.Blocks(image != "") {
		switch x.Kind {
		case "title":
			fmt.Fprintf(&b, "# %s\n\n", x.Text)
		case "h1":
			fmt.Fprintf(&b, "## %s\n\n", x.Text)
		case "h2":
			fmt.Fprintf(&b, "### %s\n\n", x.Text)
		case "p":
			fmt.Fprintf(&b, "%s\n\n", x.Text)
		case "note":
			fmt.Fprintf(&b, "*%s*\n\n", x.Text)
		case "bullet":
			fmt.Fprintf(&b, "- %s\n", x.Text)
		case "image":
			fmt.Fprintf(&b, "![%s](%s)\n\n", x.Text, image)
		case "table":
			head := x.Head
			if head[0] == "" && head[1] == "" {
				head = []string{"", ""}
			}
			fmt.Fprintf(&b, "\n| %s |\n|%s\n", strings.Join(head, " | "), strings.Repeat(" --- |", len(head)))
			for _, r := range x.Rows {
				cs := make([]string, len(r))
				for i, c := range r {
					cs[i] = cell(c)
				}
				fmt.Fprintf(&b, "| %s |\n", strings.Join(cs, " | "))
			}
			b.WriteString("\n")
		}
	}
	return strings.ReplaceAll(b.String(), "\n\n\n", "\n\n")
}

// MarkdownZip is the Markdown with its picture beside it.
func (d Doc) MarkdownZip(base string, png []byte) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	img := ""
	if len(png) > 0 {
		img = base + "-diagram.png"
	}
	w, err := create(z, d.Facts.Generated, base+"/"+base+".md")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(d.Markdown(img))); err != nil {
		return nil, err
	}
	if img != "" {
		w, err := create(z, d.Facts.Generated, base+"/"+img)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(png); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const css = `body{font:10.5pt/1.5 -apple-system,"Segoe UI",Inter,Helvetica,Arial,sans-serif;color:#111827;max-width:180mm;margin:0 auto;padding:12mm 0}
h1{font-size:22pt;margin:0 0 2pt;color:#0b1220}h2{font-size:14pt;margin:20pt 0 6pt;padding-bottom:3pt;border-bottom:2px solid #0078d4;color:#0b1220;break-after:avoid}
h3{font-size:11.5pt;margin:14pt 0 4pt;color:#1f2a3a;break-after:avoid}p{margin:0 0 7pt}ul{margin:0 0 8pt;padding-left:16pt}li{margin:2pt 0}
.note{color:#56657a;font-style:italic;font-size:9pt}
table{border-collapse:collapse;width:100%;margin:6pt 0 10pt;font-size:9pt;break-inside:auto}tr{break-inside:avoid}
th{background:#eef3f9;color:#1f2a3a;text-align:left;font-weight:600}th,td{border:1px solid #d5dde7;padding:3pt 5pt;vertical-align:top}
table.kv th{display:none}table.kv td:first-child{color:#56657a;width:32%}
figure{margin:8pt 0 12pt}figure img{width:100%;border:1px solid #d5dde7;border-radius:6px}figcaption{color:#56657a;font-size:9pt;text-align:center;margin-top:3pt}
@page{size:A4;margin:14mm 16mm}`

// HTML renders a self-contained page (the picture inline), for the app's
// preview and to print as PDF.
func (d Doc) HTML(png []byte) string {
	var b strings.Builder
	e := html.EscapeString
	fmt.Fprintf(&b, "<!DOCTYPE html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>%s</title><style>%s</style></head><body>", e(d.Facts.Name+": design"), css)
	inList := false
	for _, x := range d.Blocks(len(png) > 0) {
		if inList && x.Kind != "bullet" {
			b.WriteString("</ul>")
			inList = false
		}
		switch x.Kind {
		case "title":
			fmt.Fprintf(&b, "<h1>%s</h1>", e(x.Text))
		case "h1":
			fmt.Fprintf(&b, "<h2>%s</h2>", e(x.Text))
		case "h2":
			fmt.Fprintf(&b, "<h3>%s</h3>", e(x.Text))
		case "p":
			fmt.Fprintf(&b, "<p>%s</p>", e(x.Text))
		case "note":
			fmt.Fprintf(&b, "<p class=\"note\">%s</p>", e(x.Text))
		case "bullet":
			if !inList {
				b.WriteString("<ul>")
				inList = true
			}
			fmt.Fprintf(&b, "<li>%s</li>", e(x.Text))
		case "image":
			fmt.Fprintf(&b, "<figure><img alt=\"%s\" src=\"data:image/png;base64,%s\"><figcaption>%s</figcaption></figure>", e(x.Text), base64.StdEncoding.EncodeToString(png), e(x.Text))
		case "table":
			cls := ""
			if x.Head[0] == "" && len(x.Head) == 2 {
				cls = " class=\"kv\""
			}
			fmt.Fprintf(&b, "<table%s><thead><tr>", cls)
			for _, h := range x.Head {
				fmt.Fprintf(&b, "<th>%s</th>", e(h))
			}
			b.WriteString("</tr></thead><tbody>")
			for _, r := range x.Rows {
				b.WriteString("<tr>")
				for _, c := range r {
					fmt.Fprintf(&b, "<td>%s</td>", e(c))
				}
				b.WriteString("</tr>")
			}
			b.WriteString("</tbody></table>")
		}
	}
	if inList {
		b.WriteString("</ul>")
	}
	b.WriteString("</body></html>")
	return b.String()
}

// create adds a compressed file stamped with the document's time (zip's
// default is 1980).
func create(z *zip.Writer, t time.Time, name string) (io.Writer, error) {
	if t.IsZero() {
		t = time.Now()
	}
	return z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: t})
}

// pngSize reads a PNG's pixel size.
func pngSize(png []byte) (int, int, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(png))
	return c.Width, c.Height, err
}
