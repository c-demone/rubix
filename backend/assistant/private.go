package assistant

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/c-demone/rubix/backend/ir"
)

// Private keeps what identifies an organisation, and secrets, from the model
// provider. Tool results go out with stand-ins (Hide) and what the model sends
// back gets the real values again (Restore), so a proposal that carries them
// through is unchanged. It covers:
//
//   - every GUID: subscription, tenant and object IDs, also inside Azure
//     resource IDs. The stand-in is a valid GUID, so drafts still validate.
//   - email addresses
//   - passwords, SSH keys and VM scripts (user data, custom data)
//
// Names, sizes, address ranges and rules do go to the provider: they are the
// design. So does what the person types, with the same values hidden.
type Private struct {
	mu     sync.Mutex
	fake   map[string]string // real -> stand-in
	real   map[string]string // stand-in -> real
	secret []string          // real secrets, for text that quotes them
}

// privateKeys are the resource properties whose values are secrets or may hold them.
var privateKeys = map[string]bool{"admin_password": true, "ssh_key": true, "user_data": true, "custom_data": true}

var (
	guidRe  = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`)
)

func NewPrivate() *Private {
	return &Private{fake: map[string]string{}, real: map[string]string{}}
}

func (p *Private) standIn(v, format string) string {
	if _, ours := p.real[v]; ours {
		return v
	}
	if f, ok := p.fake[v]; ok {
		return f
	}
	f := fmt.Sprintf(format, len(p.fake)+1)
	p.fake[v], p.real[f] = f, v
	return f
}

// Learn takes note of a diagram's secrets, so they're hidden wherever a tool
// quotes them, such as in generated Terraform.
func (p *Private) Learn(d *ir.Diagram) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, r := range d.Resources {
		q := r.Properties
		for _, v := range []string{q.AdminPassword, q.SSHKey, q.UserData, q.CustomData} {
			p.keep(v)
		}
	}
}

func (p *Private) keep(v string) string {
	if v == "" || v == ir.SSHKeyFromConnection || p.real[v] != "" {
		return v
	}
	if p.fake[v] == "" {
		p.secret = append(p.secret, v)
	}
	return p.standIn(v, "(kept private %d)")
}

// Hide replaces private values in a tool's result.
func (p *Private) Hide(result string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return walk(result, func(key, s string) string {
		if privateKeys[key] {
			return p.keep(s)
		}
		for _, v := range p.secret {
			quoted := strings.Trim(strconv.Quote(v), `"`)
			for _, form := range []string{v, quoted, base64.StdEncoding.EncodeToString([]byte(v))} {
				if len(form) >= 6 {
					s = strings.ReplaceAll(s, form, p.fake[v])
				}
			}
		}
		s = guidRe.ReplaceAllStringFunc(s, func(g string) string { return p.standIn(g, "00000000-0000-4000-8000-%012d") })
		return emailRe.ReplaceAllStringFunc(s, func(m string) string { return p.standIn(m, "person%d@example.com") })
	})
}

// Restore puts the real values back in what the model sends to a tool.
func (p *Private) Restore(args json.RawMessage) json.RawMessage {
	p.mu.Lock()
	defer p.mu.Unlock()
	return json.RawMessage(walk(string(args), func(_, s string) string { return p.restore(s) }))
}

// Show puts the real values back in the model's words, for the person.
func (p *Private) Show(text string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.restore(text)
}

func (p *Private) restore(s string) string {
	if v, ok := p.real[s]; ok {
		return v
	}
	back := func(m string) string {
		if v, ok := p.real[strings.ToLower(m)]; ok {
			return v
		}
		return m
	}
	return emailRe.ReplaceAllStringFunc(guidRe.ReplaceAllStringFunc(s, back), back)
}

// walk applies f to every string in a JSON document, with the key it's under;
// text that isn't JSON is one string.
func walk(doc string, f func(key, s string) string) string {
	dec := json.NewDecoder(strings.NewReader(doc))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil || dec.More() {
		return f("", doc)
	}
	var visit func(key string, v any) any
	visit = func(key string, v any) any {
		switch t := v.(type) {
		case map[string]any:
			for k, x := range t {
				t[k] = visit(k, x)
			}
		case []any:
			for i, x := range t {
				t[i] = visit(key, x)
			}
		case string:
			return f(key, t)
		}
		return v
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(visit("", v)); err != nil {
		return f("", doc)
	}
	return strings.TrimSuffix(b.String(), "\n")
}
