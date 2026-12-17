package security

import (
	"errors"
	"testing"
)

func TestAuthSubjectCandidateSharedGrantCoreKeepsPublicSix(t *testing.T) {
	for _, c := range []struct{ action, resource, service, mode string }{
		{"database.document.get", "database/collections/items/documents/one", "database", "caller"}, {"database.document.create", "database/collections/items/documents/one", "database", "caller"}, {"database.document.update", "database/collections/items/documents/one", "database", "caller"}, {"database.document.delete", "database/collections/items/documents/one", "database", "caller"}, {"storage.file.metadata", "storage/files/11111111-1111-4111-8111-111111111111", "storage", "service"}, {"realtime.channel.publish", "realtime/channels/one", "realtime", "service"},
	} {
		t.Run(c.action, func(t *testing.T) {
			g := []Grant{{Service: c.service, Actions: []string{c.action}, Resources: []string{c.resource}, Mode: c.mode, MaxCalls: 2}}
			if Authorize(c.action, c.resource, "subject", c.mode, 0, g, g) != nil {
				t.Fatal("existing action changed")
			}
			if Authorize(c.action, c.resource, "subject", c.mode, 2, g, g) == nil {
				t.Fatal("existing cumulative cap weakened")
			}
		})
	}
	if _, e := ParseAction("auth.subject.metadata", "auth/subjects/self"); !errors.Is(e, ErrUnavailable) {
		t.Fatal("candidate registered globally")
	}
	if Authorize("auth.subject.metadata", "auth/subjects/self", "subject", "caller", 0, []Grant{}) == nil {
		t.Fatal("public Authorize admits candidate")
	}
}
func TestAuthSubjectCandidateLiteralAndFiveLayerIntersection(t *testing.T) {
	grant := []Grant{{Service: "auth", Actions: []string{"auth.subject.metadata"}, Resources: []string{"auth/subjects/self"}, Mode: "caller", MaxCalls: 2}}
	layers := [][]Grant{grant, grant, grant, grant, grant}
	if e := AuthorizeAuthSubjectCandidate("auth.subject.metadata", "auth/subjects/self", "subject", "caller", 1, layers...); e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		action, resource, subject, mode string
		calls                           int
		empty                           bool
	}{
		{"auth.subject.get", "auth/subjects/self", "subject", "caller", 0, false}, {"auth.subject.metadata", "auth/subjects/%73elf", "subject", "caller", 0, false}, {"auth.subject.metadata", "auth/subjects/other", "subject", "caller", 0, false}, {"auth.subject.metadata", "auth/subjects/self", "", "caller", 0, false}, {"auth.subject.metadata", "auth/subjects/self", "subject", "service", 0, false}, {"auth.subject.metadata", "auth/subjects/self", "subject", "caller", 2, false}, {"auth.subject.metadata", "auth/subjects/self", "subject", "caller", 0, true},
	} {
		copyLayers := append([][]Grant(nil), layers...)
		if c.empty {
			copyLayers[4] = nil
		}
		if AuthorizeAuthSubjectCandidate(c.action, c.resource, c.subject, c.mode, c.calls, copyLayers...) == nil {
			t.Fatal("candidate authority widened", c.action, c.mode, c.empty)
		}
	}
	if AuthorizeAuthSubjectCandidate("auth.subject.metadata", "auth/subjects/self", "subject", "caller", 0) == nil {
		t.Fatal("missing layers allowed")
	}
}
