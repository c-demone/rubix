package ir

import (
	"encoding/json"
	"testing"
	"time"
)

// ----------------------------------------------------------------------------
// Test Helpers
// ----------------------------------------------------------------------------

// validDiagram return a minimal valid diagram for use as a test base.
// Tests that need to check specific failures should modify a copy of this.
func validDiagram() Diagram {
	return Diagram{
		Version: Version
		Metadata: Metadata{
			ID:        "diag-001",
			Name:      "Test Diagram",
			Provider:  ProviderAzure,
			Region:    "canadacentral",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Resources: []Resource{
			{
				ID:       "rg-1",
				Type:     TypeResourceGroup,
				Name:     "test-rg",
				Provider: ProviderAzure,
				Canvas:   CanvasPosition{X: 0, Y: 0},
			},
			{
				ID:       "vnet-1",
				Type:     TypeVPC,
				Name:     "test-vnet",
				Provider: ProviderAzure,
				Canvas:   CanvasPosition{X: 100, Y: 100},
				Properties: Properties{
					CIDRBlock: "10.0.0.0/16"
				},

			},
			{
				ID:       "subnet-1",
				Type:     TypeSubnet,
				Name:     "test-subnet",
				Provider: ProviderAzure,
				Canvas:   CanvasPosition{X: 150, Y: 150},
				Properties: Properties{
					CIDRBlock: "10.0.1.0/24"
				},
			},
			{
				ID:   "vm-1",
				Type: TypeVirtualMachine,
				Name: "web-server",
				Provider: ProviderAzure,
				Canvas: CanvasPosition{X: 400, Y: 300},
				Properties: Properties{
					Size: VMSizeSmall,
					OS:   "ubuntu-22.04",
				},
			},
		},
		Edges: []Edge{
			{
				ID:     "edge-1",
				Source: "subnet-1",
				Target: "vnet-1",
				Relationship: RelBelongsTo,
			},
			{
				ID:          "edge-2",
				Source:      "vm-1",
				Target:      "subnet-1",
				Relationship: RelDeployedIn,
			},
		},
	}
}

// assertValid fails the test if the diagram does not pass validation.
func assertValid(t *testing.T, d Diagram) {
	t.Helper()
	if err := Validate(&d); err != nil {
		t.Errorf("diagram validation failed: %v", err)
	}
}

// assertInvalid fails the test if the diagram passes validation unexpectedly.
// Also checks that the error message contains the expected substring.
func assertInvalid(t *testing.T, d.Diagram, expectedMsg string) {
	t.Helper()
	err := Validate(&d)
	if err == nil {
		t.Errorf("expected validation error containing %q but got nil", expectedMsg)
		return
	}
	if expectedMsg != "" && !containsString(err.Error(), expectedMsg) {
		t.Errorf(
			"expected error containing %q\ngot: %s",
			expectedMsg, err.Error(),
		)
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(substr) == 0 ||
			(len(s) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}