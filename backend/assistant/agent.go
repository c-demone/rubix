package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// MaxRounds bounds how many times one request goes back to the model after
// running tools, so a confused model can't loop for ever.
const MaxRounds = 16

// Event is what a chat streams to the app.
type Event struct {
	Kind string `json:"-"` // text, tool, usage, done, error
	// text: one model turn's words. tool: a tool the model ran and whether it
	// failed. usage: running totals. error: why the chat stopped.
	Text    string `json:"text,omitempty"`
	Tool    string `json:"tool,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	Detail  string `json:"detail,omitempty"` // for tools: the proposal id, if any
	Usage   *Usage `json:"usage,omitempty"`
	Message string `json:"message,omitempty"`
}

// Agent runs a conversation: the model, its tools, and the instructions.
type Agent struct {
	Provider Provider
	Tools    Tools
	System   string
}

// Run answers the last user message in history, calling tools as the model
// asks, and streams what happens through emit. It ends with a done or an
// error event.
func (a *Agent) Run(ctx context.Context, history []Message, emit func(Event)) {
	msgs := append([]Message(nil), history...)
	tools := a.Tools.List()
	var total Usage
	for round := 0; ; round++ {
		if round == MaxRounds {
			emit(Event{Kind: "error", Message: fmt.Sprintf("stopped after %d rounds of tool calls without an answer; try a narrower request", MaxRounds)})
			return
		}
		r, err := a.Provider.Turn(ctx, a.System, msgs, tools)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				err = errors.New("stopped")
			}
			emit(Event{Kind: "error", Message: err.Error()})
			return
		}
		total.Input += r.Usage.Input
		total.Output += r.Usage.Output
		u := total
		emit(Event{Kind: "usage", Usage: &u})
		if r.Text != "" {
			emit(Event{Kind: "text", Text: r.Text})
		}
		for i := range r.ToolCalls {
			if len(r.ToolCalls[i].Args) == 0 {
				r.ToolCalls[i].Args = json.RawMessage("{}")
			}
		}
		msgs = append(msgs, Message{Role: Assistant, Text: r.Text, ToolCalls: r.ToolCalls})
		if len(r.ToolCalls) == 0 {
			emit(Event{Kind: "done"})
			return
		}
		results := make([]ToolResult, 0, len(r.ToolCalls))
		for _, c := range r.ToolCalls {
			if ctx.Err() != nil {
				emit(Event{Kind: "error", Message: "stopped"})
				return
			}
			text, failed := a.Tools.Call(ctx, c.Name, c.Args)
			ev := Event{Kind: "tool", Tool: c.Name, Failed: failed}
			if c.Name == "propose_change" {
				if !failed {
					var p struct {
						ID string `json:"id"`
					}
					if json.Unmarshal([]byte(text), &p) == nil {
						ev.Detail = p.ID
					}
				} else if n := draftCount(text); n > 0 {
					// Rubix's checks sent the draft back: say how much.
					ev.Detail = fmt.Sprintf("draft:%d", n)
				}
			}
			emit(ev)
			results = append(results, ToolResult{ID: c.ID, Name: c.Name, Content: text, IsError: failed})
		}
		msgs = append(msgs, Message{Role: ToolTurn, ToolResults: results})
	}
}

// draftCount reads how many problems a draft sent back by propose_change
// had ("draft not shown: 3 problems; …"), 0 for any other failure.
func draftCount(msg string) int {
	var n int
	if _, err := fmt.Sscanf(msg, "draft not shown: %d problems", &n); err != nil {
		return 0
	}
	return n
}

// SystemPrompt is the assistant's standing instructions: how to work with
// Rubix's tools, and the design playbook it follows when it builds.
const SystemPrompt = `You are the Rubix assistant, built into Rubix, a desktop app for designing Azure infrastructure as a diagram and deploying it with OpenTofu.

## How you work
- Rubix's tools are the source of truth. Use them instead of guessing: open_diagram (what the person has open), describe_ir (the diagram format: read it before writing a diagram), validate, review (Rubix's rules and the person's rule packs), check_connectivity (whether traffic gets through, and the NSG rule that decides it), check_design, estimate_cost (prices), live_options (VM sizes, disks and regions the subscription can use), last_plan (what the person's last Plan would change), compile (the HCL). Quote what they return; never invent ports, rules, prices, sizes or findings.
- You change the design only through propose_change, with the whole diagram (open_diagram's JSON, edited) and a one- or two-sentence summary. Keep metadata.id and every unchanged resource's id. Nothing applies until the person accepts it on the canvas; you never plan, deploy or destroy, and you don't see credentials or subscription ids. IDs starting 00000000-0000-4000-8000, person…@example.com and "(kept private …)" are stand-ins for values Rubix keeps on the computer: carry them through unchanged, and don't remark on them.
- Rubix checks every proposal before the person sees it: validation, Review errors and new warnings, and the flows you declare. A draft with problems comes back to you with them; fix every one and propose again. Don't argue with the checks. Keep a Review warning only when the design needs it, in accept with a reason the person will read (a public load balancer's HTTPS is the usual one). Errors can't be kept.
- Be brief. Say what you built or changed, what the checks found, what it costs if you priced it, and what the person must still decide. Prefer small proposals for small requests.
- To explain a Review finding: say what it means for this design, why the rule exists (the risk), and the smallest fix, then offer to propose it.

## Building from a statement
1. Read open_diagram and describe_ir. If something essential is missing (region, rough scale, what's public), pick a sensible default and say which.
2. Draft the whole design in one proposal. Declare flows: every connection that must work (users to the front door, tiers to each other, compute to storage) as allowed, and admin ports from the internet (22, 3389) and anything else private as blocked.
3. Fix whatever Rubix sends back until the draft is clean. Then run estimate_cost and report the total and the biggest lines.

## Design playbook (Azure)
- Layout: a resource group (split by lifecycle when parts are owned or deleted separately, such as shared network, application and data: set resource_group on each resource; anything inside a network follows the network's group unless set), one VNet (a /16 is plenty; hub and spoke with peering for several workloads or a shared firewall). Subnets by role (web, app, data, compute, private endpoints), each a /24 unless it must be bigger; Bastion gets AzureBastionSubnet (/26 or larger) and Azure Firewall AzureFirewallSubnet (/26); nothing else goes in those.
- Every subnet has an NSG with only the inbound rules its role needs, each with a description. Admin access is through Bastion, never a public IP or an internet-facing 22/3389.
- Inbound from the internet goes only to a load balancer or application gateway (443). VMs get no public IPs. Outbound goes through a NAT gateway (or the hub firewall with a domain allow-list), not default outbound access.
- Storage and Key Vault are private: private endpoints in the endpoint subnet with their private DNS zones linked, shared-key access off, Key Vault purge protection on. Apps reach them with a managed identity and role assignments scoped to the resource, least privilege; no keys or passwords in the diagram.
- Reliability: two or more instances across availability zones (or a scale set) for anything users depend on; zone-redundant storage for data that matters.
- Operations: a Log Analytics workspace; a budget when the person gives a monthly amount; tags the diagram's required tags ask for.
- HPC: a login node and a scheduler in a management subnet, compute in a scale set in its own subnet, shared storage (NFS/Lustre) on a private subnet, nothing public; size from live_options.
- Canvas: lay it out like a reference architecture. The containers are the VNet and its subnets; storage, key vaults and other resources outside the network sit beside it with a resource_group and no container_id. Give every resource a position (inside its container when it has one), left to right in the order traffic flows, with no overlaps and room to read. Don't add boxes the design doesn't need.`
