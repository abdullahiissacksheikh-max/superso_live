package security

const AuthSubjectMetadataAction = "auth.subject.metadata"
const AuthSubjectMetadataResource = "auth/subjects/self"
const AuthSubjectCandidateMaxBytes = 512

// AuthSubjectCandidateAction describes ONE fixed unregistered candidate, never
// an arbitrary parsed-action builder. Global ParseAction stays the public six.
func AuthSubjectCandidateAction(action, resource string) (Action, error) {
	if action != AuthSubjectMetadataAction || resource != AuthSubjectMetadataResource {
		return Action{}, ErrUnavailable
	}
	return Action{Service: "auth", Operation: "subject.metadata", Resource: AuthSubjectMetadataResource}, nil
}

// AuthorizeAuthSubjectCandidate accepts one fixed UNREGISTERED engineering
// candidate. It does not extend ParseAction, issue a capability, authenticate an
// actor or accept an arbitrary parsed Action. Native Runtime proof remains vital.
func AuthorizeAuthSubjectCandidate(action, resource, subject, mode string, calls int, layers ...[]Grant) error {
	fixed, e := AuthSubjectCandidateAction(action, resource)
	if e != nil {
		return e
	}
	if mode != "caller" || subject == "" {
		return ErrActorRequired
	}
	return authorizeParsedAction(action, fixed, subject, mode, calls, layers...)
}
