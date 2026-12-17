package gateway

import "context"

// InspectPublished obtains the authenticated birth and header identity for an
// independent inventory decision. It cannot issue permits or remove ciphertext.
func (s *Store) InspectPublished(ctx context.Context, object ObjectSpec) (ObjectObservation, error) {
	var none ObjectObservation
	if s == nil || ctx == nil || ctx.Err() != nil {
		return none, ErrDenied
	}
	spec, e := canonical(object)
	if e != nil || spec != object {
		return none, ErrDenied
	}
	if _, e = s.authorize(ctx, "inventory-object", spec); e != nil {
		return none, e
	}
	root, e := s.pendingRoot()
	if e != nil {
		return none, e
	}
	defer root.Close()
	obs, _, e := s.observePublished(ctx, root, identity(spec))
	if e != nil || obs.Object != spec {
		return none, ErrUnavailable
	}
	return obs, nil
}
