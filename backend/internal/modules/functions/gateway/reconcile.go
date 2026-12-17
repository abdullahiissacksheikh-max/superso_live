package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

type ReferenceDecision uint8

const (
	ReferenceUnknown ReferenceDecision = iota
	ReferenceReachable
	ReferenceHeld
	ReferenceUnreferenced
	// ReferenceSettled permits retirement of a pending intent only. The Core
	// transaction already recorded the exact ciphertext's release.
	ReferenceSettled
)

// ObjectObservation is decrypted authenticated gateway metadata, not guest input.
// HeaderSHA256 fingerprints CIPHERTEXT metadata, never a plaintext ObjectSpec.
type ObjectObservation struct {
	Object       ObjectSpec
	CreatedAt    time.Time
	HeaderSHA256 string
}
type ReferenceState struct {
	Scope                      ObjectSpec
	Decision                   ReferenceDecision
	CheckedAt                  time.Time // current trusted database wall time
	AdmissionHolds, LiveLeases *int64    // nil is unknown, never an implicit zero
}

// CoreReferenceOracle must authorize trusted GC and hold native project/object,
// retained-reference, admission and physical-lease guards across the callback.
// Missing rows/errors alone do not prove no references. The callback context
// must carry same-transaction authority to policy/quota adapters; reacquiring a
// caller-held project lock through a second DB connection is forbidden.
type CoreReferenceOracle interface {
	WithObjectGuard(context.Context, ObjectObservation, func(context.Context, ReferenceState) error) error
}
type ReconcileOptions struct {
	// Only narrows enumeration to one independently authorised object. The
	// observed metadata and evidence must still match under the Core guard.
	Only  *ObjectSpec
	Limit int
	After string
	Grace time.Duration
}
type ReconcileResult struct {
	Scanned, Retained, Young, Unreconciled, Removed, Settled, PendingPhysical int
	NextCursor                                                                *string
}
type publishedIntent struct {
	Schema   string     `json:"schema"`
	Binding  string     `json:"binding"`
	Metadata WrappedKey `json:"metadata"`
}

const intentSchema = "superso.functions.published-erasure/1"

// ReconcilePublished never assumes an unavailable Core means no references.
// Native guard→data lock order matches upload paths. The public API always uses
// the real clock; only package tests can supply the private aging clock seam.
func (s *Store) ReconcilePublished(ctx context.Context, oracle CoreReferenceOracle, opts ReconcileOptions) (ReconcileResult, error) {
	return s.reconcilePublished(ctx, oracle, opts, time.Now)
}
func (s *Store) reconcilePublished(ctx context.Context, oracle CoreReferenceOracle, opts ReconcileOptions, now func() time.Time) (ReconcileResult, error) {
	var out ReconcileResult
	if s == nil || nilish(oracle) || now == nil {
		return out, ErrUnavailable
	}
	if opts.Limit < 1 || opts.Limit > 100 || opts.After != "" && !validDigest(opts.After) {
		return out, ErrDenied
	}
	if opts.Grace == 0 {
		opts.Grace = 10 * time.Minute
	}
	if opts.Grace < 10*time.Minute || opts.Grace > 24*time.Hour {
		return out, ErrDenied
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	permit, err := s.authorize(ctx, "reconcile", ObjectSpec{})
	if err != nil {
		return out, err
	}
	pending, err := s.pendingRoot()
	if err != nil {
		return out, err
	}
	defer pending.Close()
	// Snapshot only while holding the data lock; release BEFORE any Core guard.
	release, err := s.lock(ctx, false)
	if err != nil {
		return out, err
	}
	names, err := objectList(s.data, permit.MaxObjects)
	release()
	if err != nil {
		return out, err
	}
	pendingNames, err := intentList(pending, permit.MaxObjects)
	if err != nil {
		return out, err
	}
	idsMap := map[string]bool{}
	for _, name := range names {
		idsMap[strings.TrimSuffix(name, ".object")] = true
	}
	for _, id := range pendingNames {
		idsMap[id] = true
	}
	only := ""
	if opts.Only != nil {
		only = identity(*opts.Only)
	}
	ids := []string{}
	for id := range idsMap {
		if id > opts.After && (only == "" || id == only) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	more := len(ids) > opts.Limit
	if more {
		ids = ids[:opts.Limit]
	}
	if more && len(ids) > 0 {
		cursor := ids[len(ids)-1]
		out.NextCursor = &cursor
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		out.Scanned++
		obs, fromIntent, e := s.observePublished(ctx, pending, id)
		if e != nil {
			out.Unreconciled++
			continue
		}
		if obs.CreatedAt.IsZero() || now().Sub(obs.CreatedAt) < opts.Grace {
			out.Young++
			continue
		}
		called := false
		settled := false
		e = oracle.WithObjectGuard(ctx, obs, func(guardCtx context.Context, state ReferenceState) error {
			if called || guardCtx == nil {
				return ErrUnavailable
			}
			called = true
			if ctx.Err() != nil {
				return ctx.Err()
			}
			deadline, _ := ctx.Deadline()
			bounded, cancelGuard := context.WithDeadline(guardCtx, deadline)
			stop := context.AfterFunc(ctx, cancelGuard)
			defer stop()
			defer cancelGuard()
			guardCtx = bounded
			if state.Scope != obs.Object || state.CheckedAt.IsZero() || now().Sub(state.CheckedAt) > 5*time.Second || state.CheckedAt.Sub(now()) > 5*time.Second {
				return ErrUnavailable
			}
			switch state.Decision {
			case ReferenceReachable, ReferenceHeld:
				out.Retained++
				return nil
			case ReferenceSettled:
				if !fromIntent || state.AdmissionHolds == nil || state.LiveLeases == nil || *state.AdmissionHolds != 0 || *state.LiveLeases != 0 {
					return ErrUnavailable
				}
				if _, err := s.authorize(guardCtx, "reconcile-object", obs.Object); err != nil {
					return err
				}
				unlock, err := s.lock(guardCtx, true)
				if err != nil {
					return err
				}
				defer unlock()
				if _, err := s.data.Lstat(fileName(obs.Object)); !isMissing(err) {
					return ErrUnavailable
				}
				if !errors.Is(s.marker(identity(obs.Object)+".erased", obs.Object, false), ErrErased) {
					return ErrUnavailable
				}
				settled = true
				return nil
			case ReferenceUnreferenced:
				if state.AdmissionHolds == nil || state.LiveLeases == nil || *state.AdmissionHolds != 0 || *state.LiveLeases != 0 {
					return ErrUnavailable
				}
			default:
				return ErrUnavailable
			}
			if _, err := s.authorize(guardCtx, "reconcile-object", obs.Object); err != nil {
				return err
			}
			if !fromIntent {
				if _, checkErr := s.data.Lstat(fileName(obs.Object)); isMissing(checkErr) {
					return nil
				} else if checkErr != nil {
					return checkErr
				}
			}
			// Persist encrypted recovery intent before logical revoke/physical mutation.
			if err := s.writeIntent(guardCtx, pending, obs); err != nil {
				return err
			}
			if err := s.writeMarker(guardCtx, obs.Object, false); err != nil {
				return err
			}
			unlock, err := s.lock(guardCtx, true)
			if err != nil {
				out.PendingPhysical++
				return err
			}
			defer unlock()
			if now().Sub(state.CheckedAt) > 5*time.Second {
				return ErrUnavailable
			}
			if _, err = s.authorize(guardCtx, "reconcile-object", obs.Object); err != nil {
				return err
			}
			f, err := openRegular(s.data, fileName(obs.Object))
			if err == nil {
				h, raw, readErr := readProtectedHeader(guardCtx, f, s.options.Vault)
				f.Close()
				if readErr != nil || h.Object != obs.Object || !h.CreatedAt.Equal(obs.CreatedAt) || digest(raw) != obs.HeaderSHA256 {
					return ErrIntegrity
				}
				if guardCtx.Err() != nil || now().Sub(state.CheckedAt) > 5*time.Second {
					return ErrUnavailable
				}
				if err = s.data.Remove(fileName(obs.Object)); err != nil {
					return err
				}
				if err = syncDir(s.data); err != nil {
					return err
				}
				out.Removed++
			} else if !isMissing(err) {
				return err
			} else if !fromIntent {
				return ErrUnavailable
			}
			if err = syncDir(s.data); err != nil {
				return err
			}
			if err = s.options.Quota.Erased(guardCtx, obs.Object); err != nil {
				return err
			}
			settled = true
			return nil
		})
		if e != nil || !called {
			out.Unreconciled++
			continue
		}
		// A failed native commit retains intent; physical counters are never assumed
		// committed merely because a callback ran. Quota effects must be idempotent.
		if settled {
			if err = pending.Remove(id + ".intent"); err != nil && !isMissing(err) {
				out.Unreconciled++
				continue
			}
			if err = syncDir(pending); err != nil {
				out.Unreconciled++
				continue
			}
			out.Settled++
		}
	}
	return out, nil
}
func (s *Store) pendingRoot() (*os.Root, error) {
	err := s.journal.Mkdir("published-pending", 0700)
	if err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	if err == nil {
		if err = syncDir(s.journal); err != nil {
			return nil, err
		}
	}
	before, err := s.journal.Lstat("published-pending")
	if err != nil || !before.IsDir() || before.Mode().Perm() != 0700 {
		return nil, ErrDenied
	}
	root, err := s.journal.OpenRoot("published-pending")
	if err != nil {
		return nil, err
	}
	after, err := root.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		root.Close()
		return nil, ErrDenied
	}
	return root, nil
}
func intentList(root *os.Root, max int) ([]string, error) {
	f, e := root.Open(".")
	if e != nil {
		return nil, e
	}
	defer f.Close()
	ids := []string{}
	count := 0
	for {
		entries, e := f.ReadDir(128)
		for _, entry := range entries {
			count++
			if count > max+16 {
				return nil, ErrQuota
			}
			name := entry.Name()
			if strings.HasSuffix(name, ".intent") {
				id := strings.TrimSuffix(name, ".intent")
				if !validDigest(id) {
					return nil, ErrIntegrity
				}
				ids = append(ids, id)
			}
		}
		if e == io.EOF {
			return ids, nil
		}
		if e != nil {
			return nil, e
		}
	}
}
func (s *Store) readIntent(ctx context.Context, root *os.Root, id string) (ObjectObservation, error) {
	var obs ObjectObservation
	f, e := openRegular(root, id+".intent")
	if e != nil {
		return obs, e
	}
	defer f.Close()
	raw, e := io.ReadAll(io.LimitReader(f, (16<<10)+1))
	if e != nil || len(raw) > 16<<10 {
		return obs, ErrIntegrity
	}
	var signed Signed
	if json.Unmarshal(raw, &signed) != nil || verifySigned(signed, s.options.JournalKeys, "superso.functions.object-erasure/1") != nil {
		return obs, ErrIntegrity
	}
	var intent publishedIntent
	decoder := json.NewDecoder(bytes.NewReader(signed.Payload))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&intent) != nil || intent.Schema != intentSchema || intent.Binding != id {
		return obs, ErrIntegrity
	}
	canonical, _ := json.Marshal(intent)
	if !bytes.Equal(canonical, signed.Payload) {
		return obs, ErrIntegrity
	}
	plain, e := s.options.Vault.OpenMetadata(ctx, "published-erasure/"+id, intent.Metadata)
	if e != nil {
		return obs, e
	}
	defer clear(plain)
	decoder = json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&obs) != nil {
		return obs, ErrIntegrity
	}
	canonical, _ = json.Marshal(obs)
	spec, e := canonicalSpec(obs.Object)
	if e != nil || spec != obs.Object || identity(spec) != id || obs.CreatedAt.IsZero() || !validDigest(obs.HeaderSHA256) || !bytes.Equal(canonical, plain) {
		return obs, ErrIntegrity
	}
	return obs, nil
}
func (s *Store) writeIntent(ctx context.Context, root *os.Root, obs ObjectObservation) error {
	id := identity(obs.Object)
	if old, e := s.readIntent(ctx, root, id); e == nil {
		if old.Object != obs.Object || !old.CreatedAt.Equal(obs.CreatedAt) || old.HeaderSHA256 != obs.HeaderSHA256 {
			return ErrConflict
		}
		return nil
	} else if !isMissing(e) {
		return e
	}
	raw, e := json.Marshal(obs)
	if e != nil {
		return e
	}
	defer clear(raw)
	encrypted, e := s.options.Vault.SealMetadata(ctx, "published-erasure/"+id, raw)
	if e != nil {
		return e
	}
	payload, e := json.Marshal(publishedIntent{Schema: intentSchema, Binding: id, Metadata: encrypted})
	if e != nil {
		return e
	}
	signed, e := s.options.JournalSigner.Sign(ctx, "superso.functions.object-erasure/1", payload)
	if e != nil || !bytes.Equal(signed.Payload, payload) || verifySigned(signed, s.options.JournalKeys, "superso.functions.object-erasure/1") != nil {
		return ErrUnavailable
	}
	encoded, _ := json.Marshal(signed)
	e = durableFile(root, id+".intent", encoded)
	if errors.Is(e, os.ErrExist) {
		old, err := s.readIntent(ctx, root, id)
		if err != nil {
			return err
		}
		if old.Object != obs.Object || !old.CreatedAt.Equal(obs.CreatedAt) || old.HeaderSHA256 != obs.HeaderSHA256 {
			return ErrConflict
		}
		return nil
	}
	return e
}
func (s *Store) observePublished(ctx context.Context, pending *os.Root, id string) (ObjectObservation, bool, error) {
	if obs, e := s.readIntent(ctx, pending, id); e == nil {
		return obs, true, nil
	} else if !isMissing(e) {
		return ObjectObservation{}, false, e
	}
	release, e := s.lock(ctx, false)
	if e != nil {
		return ObjectObservation{}, false, e
	}
	defer release()
	f, e := openRegular(s.data, id+".object")
	if e != nil {
		return ObjectObservation{}, false, e
	}
	defer f.Close()
	h, raw, e := readProtectedHeader(ctx, f, s.options.Vault)
	if e != nil {
		return ObjectObservation{}, false, e
	}
	if identity(h.Object) != id {
		return ObjectObservation{}, false, ErrIntegrity
	}
	return ObjectObservation{h.Object, h.CreatedAt, digest(raw)}, false, nil
}
