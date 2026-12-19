package templates_test

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/templates"
)

// Connectivity tests: what each shipped template lets through, checked
// against the network model. A template change that opens or closes a path
// fails here and has to be acknowledged.
func TestTemplateConnectivity(t *testing.T) {
	type flow struct {
		src, dst string
		port     int
		proto    string
		allowed  bool
		because  string // substring of the reason
	}
	cases := map[string]struct {
		flows   []flow
		exposed []string // ExposedToInternet, as strings
	}{
		"hpc-cluster": {
			flows: []flow{
				// Nothing has a public IP: the cluster is closed to the internet.
				{netmodel.Internet, "vm-login", 22, "tcp", false, "no public IP"},
				// Slurm traffic inside the VNet (slurmctld 6817, slurmd 6818): each
				// subnet has an NSG, and Azure's default rule allows VNet traffic.
				{"vm-c1", "vm-sched", 6817, "tcp", true, "AllowVnetInBound"},
				{"vm-sched", "vm-c4", 6818, "tcp", true, "AllowVnetInBound"},
				// The login node's NSG allows SSH from 10.0.0.0/8, which covers the compute subnet.
				{"vm-c1", "vm-login", 22, "tcp", true, "nsg-mgmt rule ssh"},
				// Other ports to the login node fall through to Azure's default VNet rule.
				{"vm-c2", "vm-login", 6817, "tcp", true, "AllowVnetInBound"},
				// Compute nodes reach the internet (package mirrors) through the NAT gateway.
				{"vm-c3", netmodel.Internet, 443, "tcp", true, "through nat-hpc's fixed public IP"},
				{"vm-login", netmodel.Internet, 443, "tcp", true, "through nat-hpc's fixed public IP"},
			},
		},
		"cyclecloud": {
			flows: []flow{
				// The server's web UI and SSH are reached through Bastion only.
				{netmodel.Internet, "vm-cc", 443, "tcp", false, "no public IP"},
				{netmodel.Internet, "vm-cc", 22, "tcp", false, "no public IP"},
				// It reaches Azure and package mirrors through the NAT gateway.
				{"vm-cc", netmodel.Internet, 443, "tcp", true, "nat-cyclecloud's fixed public IP"},
			},
		},
		"secure-hpc-landing-zone": {
			flows: []flow{
				// Nothing public: SSH comes in through Bastion only.
				{netmodel.Internet, "vm-login", 22, "tcp", false, "no public IP"},
				{netmodel.Internet, "vmss", 22, "tcp", false, "no public IP"},
				// Outbound goes through the hub firewall, which allows HTTPS to the listed domains only.
				{"vmss", netmodel.Internet, 443, "tcp", true, "leaves through afw-hpc-hub"},
				{"vm-login", netmodel.Internet, 443, "tcp", true, "leaves through afw-hpc-hub"},
				{"vmss", netmodel.Internet, 80, "tcp", false, "afw-hpc-hub blocks it"},
				// Slurm inside the spoke.
				{"vmss", "vm-sched", 6817, "tcp", true, "AllowVnetInBound"},
				{"vm-sched", "vmss", 6818, "tcp", true, "AllowVnetInBound"},
			},
		},
		"small-business-web-app": {
			flows: []flow{
				// Customers reach the site on 443 through the load balancer only.
				{netmodel.Internet, "lb", 443, "tcp", true, "reached through lb-shop"},
				{netmodel.Internet, "lb", 80, "tcp", false, "only forwards tcp/443"},
				{netmodel.Internet, "vm-web1", 22, "tcp", false, "only forwards tcp/443"},
				// Servers go out through the NAT gateway's fixed address.
				{"vm-web1", netmodel.Internet, 443, "tcp", true, "nat-shop's fixed public IP"},
			},
			exposed: []string{"vm-shop-web-1 tcp/443 via lb-shop", "vm-shop-web-2 tcp/443 via lb-shop"},
		},
		"web-tier": {
			flows: []flow{
				{netmodel.Internet, "lb", 80, "tcp", true, "reached through lb-web"},
				{netmodel.Internet, "vm-web1", 80, "tcp", true, "nsg-app rule http"},
				// The NSG allows 443 but the load balancer only forwards 80.
				{netmodel.Internet, "vm-web2", 443, "tcp", false, "only forwards tcp/80"},
				{netmodel.Internet, "vm-web1", 22, "tcp", false, "only forwards tcp/80"},
				{"vm-web1", "vm-web2", 8080, "tcp", true, "AllowVnetInBound"},
				{"vm-web2", netmodel.Internet, 443, "tcp", true, "through nat-web's fixed public IP"},
			},
			exposed: []string{"vm-web-1 tcp/80 via lb-web", "vm-web-2 tcp/80 via lb-web"},
		},
		"network-starter":  {},
		"deployer-role":    {}, // no network: a custom role only
		"state-personal":   {}, // no network: storage and a key vault
		"state-enterprise": {},
	}

	all, _ := templates.All()
	if len(all) != len(cases) {
		t.Errorf("%d templates but %d have connectivity tests; add a case for each new template", len(all), len(cases))
	}
	for _, tp := range all {
		c, ok := cases[tp.ID]
		if !ok {
			t.Errorf("%s has no connectivity tests", tp.ID)
			continue
		}
		d := tp.Diagram
		m := netmodel.Build(&d)
		if p := m.Problems(); len(p) != 0 {
			t.Errorf("%s: network problems %v", tp.ID, p)
		}
		for _, f := range c.flows {
			r := m.Reachable(f.src, f.dst, f.port, f.proto)
			if r.Allowed != f.allowed || !strings.Contains(r.Reason, f.because) {
				t.Errorf("%s: %s → %s %s/%d allowed=%v (%s); want allowed=%v containing %q",
					tp.ID, f.src, f.dst, f.proto, f.port, r.Allowed, r.Reason, f.allowed, f.because)
			}
		}
		var got []string
		for _, e := range m.ExposedToInternet() {
			got = append(got, e.String())
		}
		if strings.Join(got, "; ") != strings.Join(c.exposed, "; ") {
			t.Errorf("%s: exposed to the internet: %v, want %v", tp.ID, got, c.exposed)
		}
	}
}
