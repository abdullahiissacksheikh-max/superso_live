package credit

import "testing"

func TestRecipientListsBlockedWithoutLimits(t *testing.T) {
	var none dispatchLimits
	for _, d := range []string{"+252615000001,+252615000002", "+252615000001;+252615000002"} {
		if none.destinationReason(d) != BlockDestination {
			t.Fatalf("list %q admitted", d)
		}
	}
	if r := none.destinationReason("+252615000001"); r != "" {
		t.Fatalf("single recipient blocked: %s", r)
	}
}
