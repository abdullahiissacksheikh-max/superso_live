package management

import "context"

type actorContextKey struct{}

// copyContextActor prevents a trusted adapter/hook from mutating another
// caller's authenticated identity through slices or optional UUID pointers.
// Preserve nil versus empty scopes and optional zero UUID values exactly.
func copyContextActor(a Actor) Actor {
	if a.Scopes != nil {
		scopes := make([]string, len(a.Scopes))
		copy(scopes, a.Scopes)
		a.Scopes = scopes
	}
	if a.PrincipalID != nil {
		id := *a.PrincipalID
		a.PrincipalID = &id
	}
	if a.DashboardIntentID != nil {
		id := *a.DashboardIntentID
		a.DashboardIntentID = &id
	}
	return a
}

// ActorFromContext passes a defensive value copy of authenticated delegation to
// trusted Core adapters, never a bearer credential. Request JSON cannot set it.
func ActorFromContext(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorContextKey{}).(Actor)
	return copyContextActor(a), ok
}
func withActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, copyContextActor(a))
}
