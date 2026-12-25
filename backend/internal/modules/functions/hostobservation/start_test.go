package hostobservation

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// A build deadline is admission + exactly 5 minutes with a sub-second fraction;
// the marker rounds the deadline up and the launch time down, so a launch in
// the same second as admission measures 301 s and must still be accepted.
func TestStartRoundingBudget(t *testing.T) {
	d := strings.Repeat("a", 64)
	admitted := time.Unix(1798181293, 277037000) // fractional second, as on staging
	deadline := admitted.Add(5 * time.Minute)
	end := deadline.Unix()
	if deadline.Nanosecond() != 0 {
		end++
	}
	launch := admitted.Add(343 * time.Millisecond).Unix() // same wall-clock second
	s := Start{Stage: "staging", Certificate: d, Pool: "build", Runtime: "python-v1", Binding: d, Deployment: uuid.New(), ProjectID: uuid.New(),
		FunctionID: uuid.New(), JobID: uuid.New(), LeaseID: uuid.New(), Generation: 1, Issued: launch, Deadline: end}
	if s.Deadline-s.Issued != MaxLaunchSeconds+1 {
		t.Fatalf("fixture measures %d, want %d", s.Deadline-s.Issued, MaxLaunchSeconds+1)
	}
	if !s.valid() {
		t.Fatal("a build launched in its admission second was refused")
	}
	s.Deadline++
	if s.valid() {
		t.Fatal("a marker 302 s ahead was accepted")
	}
}
