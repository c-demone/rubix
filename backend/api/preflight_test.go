package api

import (
	"testing"

	"github.com/c-demone/rubix/backend/options"
	"github.com/c-demone/rubix/backend/review"
)

func TestPreflightFindings(t *testing.T) {
	f := preflightFinding(options.Finding{Resource: "vm", Error: true, Message: "vm: Standard_X isn't offered in canadacentral"})
	if f.Rule != "preflight.size" || f.Severity != review.Warning || f.Field != "provider_override.size" ||
		f.Message != "vm: Standard_X isn't offered in canadacentral. Deploy stops on this." {
		t.Errorf("%+v", f)
	}
	if q := preflightFinding(options.Finding{Resource: "vm", Quota: true, Message: "need 8"}); q.Rule != "preflight.quota" || q.Field != "" || q.Message != "need 8" {
		t.Errorf("%+v", q)
	}
}
