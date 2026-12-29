# Guardrails for your company

Every company has rules for what may run in its cloud: nothing published directly, traffic through the firewall, data
kept in the country. They usually live in a document, and an architect hears about them at the security review, when the
design is finished.

In Rubix they're **checked on the drawing, at every change**. Someone who breaks a rule sees which one, why it exists and
what to do, while it's still easy to change.

![Where company rules are checked](assets/diagrams/guardrails-light.svg#only-light)
![Where company rules are checked](assets/diagrams/guardrails-dark.svg#only-dark)

## What a rule looks like

```yaml
- id: company.egress-through-firewall
  title: Traffic leaves through the firewall
  severity: error
  pillar: security
  applies_to: [compute.virtual_machine]
  when: '!(egress(resource) in ["virtual_appliance", "none"])'
  message: "{name} reaches the internet without going through the firewall"
  hint: Send the subnet's traffic through the hub firewall.
```

`when` describes the **problem**. If it's true, the rule shows up in Review. It's written in
[CEL](https://cel.dev), a small language that Kubernetes and Google Cloud use too. It can only read the diagram: it can't
change anything, reach the network or run a program.

Rules can ask about more than one box's settings. `egress` follows the real path of the traffic, through route tables,
gateways and the hub. `reachable("internet", resource, 22)` answers whether the internet can get in on a port.
[All the functions](rules.md#functions).

## Three levels

| Severity | What happens | Good for |
|---|---|---|
| **error** | Plan and Deploy won't start until it's fixed. Nobody can click past a rule from a pack | What must never happen |
| **warning** | Shown in yellow, and nothing is stopped | What needs a second look, or a rule you're introducing |
| **info** | Shown in blue | Things worth knowing |

Destroy always works, so a rule can never trap something you want to remove.

## Start from our baseline

[`security-baseline.yaml`](https://github.com/c-demone/rubix/blob/master/examples/packs/security-baseline.yaml) has nine
rules that only a company can decide on. Copy it and change the lines marked `CHANGE`.

| Rule | Severity |
|---|---|
| Networks join the hub | warning |
| Traffic leaves through the firewall | error |
| Servers have no public IP address | error |
| The internet may only use HTTPS | error |
| Storage is private | error |
| Key vaults are private | error |
| Only approved regions | error |
| Resource groups say who owns them | warning |
| GPU servers need a second look | warning |

The general mistakes, such as SSH open to the internet or public blobs, are covered by
[Rubix's own rules](review.md), which are always on.

## Roll it out

1. **Try it yourself.** **Settings › Rule packs › Add pack…**, then open designs you already have. A rule that fires on
   everything is usually wrong, or belongs in a later step.
2. **Keep it in git.** A pack is one text file, so a change to a rule can be proposed, reviewed and undone like code.
3. **Start with warnings.** Give teams a few weeks to see a new rule before it stops them. Then make it an error.
4. **Install it for everyone.** An administrator puts the file in
   [the machine-wide folder](rules.md#institution-packs) with Intune, Jamf or whatever manages your computers. Packs there
   are always on, and can't be turned off, replaced or removed in the app. Someone working on their own has no such folder:
   they choose their own packs.
5. **Write hints for people.** The hint is what an architect reads at the moment they need it. Say what to do, and who
   to ask.

## What guardrails don't do

They cover work done **in Rubix, on computers you manage**. They don't stop someone who uses the portal or a script, or
installs their own copy without your pack. For the rules that matter most, use both:

| | Rubix rule | Azure Policy |
|---|---|---|
| **When** | While drawing | When Azure is asked to create it |
| **Covers** | Designs made in Rubix | Everything, from any tool |
| **Sees** | The whole design, and where traffic goes | One resource at a time, mostly |
| **Tells people** | Why, and how to fix it | That it was refused |
| **Can be got around** | By not using Rubix | Only by someone who can change the policy |

Rubix doesn't read your Azure Policy assignments, so keep the two in step yourself.
[Who secures what](who-secures-what.md) has the rest of the picture.
