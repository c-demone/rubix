package docgen

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/pricing"
	"github.com/c-demone/rubix/backend/templates"
)

func gather(t *testing.T, id string) Facts {
	t.Helper()
	tp, ok := templates.Get(id)
	if !ok {
		t.Fatal(id)
	}
	est := &pricing.Estimate{Currency: "USD", Monthly: 140.5, Lines: []pricing.Line{
		{Resource: "vm-web1", Monthly: 30.37, Kind: "priced", Detail: "Standard_B2s · Linux"},
		{Resource: "lb", Monthly: 18.25, Kind: "priced"}, {Resource: "st", Kind: "usage"}}}
	return Gather(&tp.Diagram, Input{Review: mcp.DefaultReviewer(), Estimate: est, Now: time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)})
}

func TestGather(t *testing.T) {
	f := gather(t, "small-business-web-app")
	if len(f.Resources) != 18 || f.Region == "" || f.Environment != "development" {
		t.Fatalf("basics: %d %q %q", len(f.Resources), f.Region, f.Environment)
	}
	if len(f.Networks) != 1 || len(f.Networks[0].Subnets) != 2 || f.Networks[0].Subnets[0].NSG == "" || f.Networks[0].Subnets[0].CIDR != "10.40.1.0/24" {
		t.Fatalf("networks: %+v", f.Networks)
	}
	if len(f.Inbound) != 2 || !strings.Contains(f.Inbound[0].Ports, "443") {
		t.Fatalf("inbound: %+v", f.Inbound)
	}
	if !f.Review.Valid || f.Review.Errors != 0 || f.Review.Notes == 0 {
		t.Fatalf("review: %+v", f.Review)
	}
	if f.Cost == nil || f.Cost.Lines[0].Name != "vm-shop-web-1" || f.Cost.Usage != 1 || f.Cost.Budget == 0 {
		t.Fatalf("cost: %+v", f.Cost)
	}
	var rule bool
	for _, r := range f.Rules {
		rule = rule || (r.Name == "https" && r.Ports == "443" && strings.Contains(r.Source, "internet"))
	}
	if !rule || len(f.Internal) == 0 || len(f.Posture) == 0 || len(f.Operate) < 2 {
		t.Fatalf("rules %v internal %v posture %v", f.Rules, f.Internal, f.Posture)
	}
	if strings.Contains(strings.ToLower(f.Target), "subscriptions/") {
		t.Fatal("a subscription id leaked")
	}
}

func TestCheckNumbers(t *testing.T) {
	f := gather(t, "small-business-web-app")
	p, dropped := CheckNumbers(Prose{"cost": "It costs about USD 140.50 a month. That is under budget. Expect 99.9% uptime. vm-shop-web-1 runs Standard_B2s on port 443."}, f)
	if len(dropped) != 1 || !strings.Contains(dropped[0], "99.9") {
		t.Fatalf("dropped: %q", dropped)
	}
	if !strings.Contains(p["cost"], "140.50") || !strings.Contains(p["cost"], "vm-shop-web-1 runs Standard_B2s on port 443") {
		t.Fatalf("kept: %q", p["cost"])
	}
	// The demo writer never needs anything removed.
	for _, id := range []string{"small-business-web-app", "hpc-cluster", "secure-hpc-landing-zone", "cyclecloud"} {
		f := gather(t, id)
		if _, d := CheckNumbers(DemoProse(f), f); len(d) > 0 {
			t.Errorf("%s: demo prose dropped %q", id, d)
		}
	}
}

type writer struct{ text string }

func (w writer) Turn(context.Context, string, []assistant.Message, []assistant.Tool) (assistant.Reply, error) {
	return assistant.Reply{Text: w.text}, nil
}

func TestWrite(t *testing.T) {
	f := gather(t, "small-business-web-app")
	d, err := Write(context.Background(), writer{"```json\n{\"overview\":\"A shop. It has 7 servers.\",\"architecture\":[\"First.\",\"Second.\"],\"network\":\"- lb-shop takes HTTPS\"}\n```"}, f)
	if err != nil {
		t.Fatal(err)
	}
	if d.Prose["overview"] != "A shop." || len(d.Dropped) != 1 || d.Prose["architecture"] != "First.\n\nSecond." {
		t.Fatalf("doc: %+v %q", d.Prose, d.Dropped)
	}
	if _, err := Write(context.Background(), writer{"Sorry, I can't."}, f); err == nil {
		t.Fatal("no JSON accepted")
	}
}

func testPNG() []byte {
	im := image.NewRGBA(image.Rect(0, 0, 40, 20))
	im.Set(1, 1, color.White)
	var b bytes.Buffer
	_ = png.Encode(&b, im)
	return b.Bytes()
}

func TestRender(t *testing.T) {
	f := gather(t, "small-business-web-app")
	f.Name = `Shop <&> "web"`
	d := Doc{Facts: f, Prose: DemoProse(f), Writer: "demo"}

	md := d.Markdown("shop-diagram.png")
	for _, want := range []string{"# Shop <&> \"web\": design", "## Overview", "![The diagram", "## Network flows", "| snet-shop-web |", "## Security posture", "USD 140.50", "## Deploy and operate"} {
		if !strings.Contains(md, want) && !strings.Contains(md, strings.ReplaceAll(want, "snet-shop-web", "snet-web")) {
			t.Errorf("markdown lacks %q", want)
		}
	}
	h := d.HTML(testPNG())
	if !strings.Contains(h, "Shop &lt;&amp;&gt;") || !strings.Contains(h, "data:image/png;base64,") || strings.Contains(h, "<&>") {
		t.Fatal("html escaping or picture")
	}

	b, err := d.DOCX(testPNG())
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, zf := range z.File {
		found[zf.Name] = true
		if strings.HasSuffix(zf.Name, ".xml") || strings.HasSuffix(zf.Name, ".rels") {
			r, _ := zf.Open()
			body, _ := io.ReadAll(r)
			dec := xml.NewDecoder(bytes.NewReader(body))
			for {
				if _, err := dec.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatalf("%s isn't well-formed XML: %v", zf.Name, err)
				}
			}
			if zf.Name == "word/document.xml" && !strings.Contains(string(body), "Shop &lt;&amp;&gt;") {
				t.Fatal("docx title")
			}
		}
	}
	for _, n := range []string{"[Content_Types].xml", "word/document.xml", "word/styles.xml", "word/media/diagram.png", "_rels/.rels"} {
		if !found[n] {
			t.Errorf("docx lacks %s", n)
		}
	}
	if _, err := d.DOCX([]byte("not a png")); err == nil {
		t.Error("bad picture accepted")
	}

	zb, err := d.MarkdownZip("shop", testPNG())
	if err != nil {
		t.Fatal(err)
	}
	zr, _ := zip.NewReader(bytes.NewReader(zb), int64(len(zb)))
	if len(zr.File) != 2 || zr.File[0].Name != "shop/shop.md" || zr.File[1].Name != "shop/shop-diagram.png" {
		t.Fatalf("zip: %v", zr.File)
	}
}

// A diagram that doesn't validate still gets a document, saying so.
func TestInvalid(t *testing.T) {
	d := &ir.Diagram{Metadata: ir.Metadata{Name: "x", Provider: ir.ProviderAzure, Region: "eastus"}, Resources: []ir.Resource{{ID: "a", Type: "nope", Name: "a"}}}
	f := Gather(d, Input{Review: mcp.DefaultReviewer()})
	if f.Review.Valid || len(f.Review.Issues) == 0 {
		t.Fatalf("%+v", f.Review)
	}
	if md := (Doc{Facts: f, Prose: DemoProse(f)}).Markdown(""); !strings.Contains(md, "validation problems") {
		t.Fatal(md)
	}
}
