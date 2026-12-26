package observer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/gateway"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// gatewayProfile / gatewayScope mirror cmd/functions-authority GatewayProfile
// and GatewayScope (the custody-* preimage, Object.ID and StorageKey zeroed).
type gatewayProfile struct {
	Host                         g.Host
	LedgerRoot, EvidenceSHA256   string
	KeyID, VaultID, ReceiptID    string
	Public                       ed25519.PublicKey
	MaxStoredBytes, MinFreeBytes int64
	MaxObjects                   int
}
type gatewayScope struct {
	Stage      string
	Deployment uuid.UUID
	Profile    gatewayProfile
	Object     g.ObjectSpec
}

// Tickets keeps one stable custody ticket per object binding: the gateway
// binds the first reservation to the ticket, and stat/open must renew the SAME
// ticket ("Renew the same ticket for an existing object").
type Tickets interface {
	Get(binding string) (uuid.UUID, bool, error)
	Create(binding string) (uuid.UUID, error)
}

// custody verifies custody-put/capacity/stat/open (policy role, Gateway issuer).
//
// LIMIT (stated, by design): custody is requested INSIDE the API's own
// transaction, so an object row created in that transaction is invisible to
// an independent read-only observer. For put/capacity the observer can verify
// only: the owner-pinned gateway profile, the owner project allowlist,
// environment, an allowed kind and bounds (CheckedObject). Content and digest
// are opaque to it. stat/open concern an already-recorded object, whose row
// is checked, and must reuse the ticket issued at put.
func (o *Observer) custody(ctx context.Context, raw []byte, purpose string) (json.RawMessage, error) {
	m := o.Manifest
	var s gatewayScope
	if m.Role != "policy" || o.Tickets == nil || len(m.GatewayProfile) == 0 || !strict(raw, &s) || s.Stage != m.Stage || s.Deployment != m.Deployment {
		return nil, ErrRefused
	}
	if !bytes.Equal(mustJSON(s.Profile), m.GatewayProfile) {
		return nil, ErrRefused // the exact owner-pinned gateway installation and ceilings
	}
	obj := s.Object
	if obj.ID != uuid.Nil || obj.StorageKey != "" || !sp.StageEnvironment(m.Stage, obj.Environment) || !pinnedArtifactKey(m.CustodyKinds, obj.Kind) {
		return nil, ErrRefused
	}
	probe := obj
	probe.ID = uuid.New() // bounds check only, as the authority does with the ticket
	if _, _, e := g.CheckedObject(probe); e != nil {
		return nil, ErrRefused
	}
	if o.OwnerProject(ctx, obj.ProjectID) != nil {
		return nil, ErrRefused
	}
	binding := hashOf(raw)
	var ticket uuid.UUID
	switch purpose {
	case "custody-put", "custody-capacity":
		t, ok, e := o.Tickets.Get(binding)
		if e != nil {
			return nil, ErrRefused
		}
		if !ok {
			if t, e = o.Tickets.Create(binding); e != nil {
				return nil, ErrRefused
			}
		}
		ticket = t
	case "custody-stat", "custody-open":
		t, ok, e := o.Tickets.Get(binding)
		if e != nil || !ok {
			return nil, ErrRefused // never issued at put: nothing to renew
		}
		if ok, e := o.Facts.ObjectRecorded(ctx, obj.ProjectID, obj.Environment, obj.Kind, obj.SHA256, obj.SizeBytes); e != nil || !ok {
			return nil, ErrRefused
		}
		ticket = t
	default:
		return nil, ErrRefused
	}
	return mustJSON(ticket), nil
}

// DirTickets stores tickets as root-protected files named by binding.
type DirTickets struct{ Root *os.Root }

var bindingName = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (d DirTickets) Get(binding string) (uuid.UUID, bool, error) {
	if !bindingName.MatchString(binding) {
		return uuid.Nil, false, errors.New("binding")
	}
	b, e := d.Root.ReadFile(binding)
	if errors.Is(e, fs.ErrNotExist) {
		return uuid.Nil, false, nil
	}
	if e != nil {
		return uuid.Nil, false, e
	}
	t, e := uuid.ParseBytes(bytes.TrimSpace(b))
	if e != nil || t == uuid.Nil {
		return uuid.Nil, false, errors.New("ticket")
	}
	return t, true, nil
}

// Create is crash-safe (K1): the ticket is written to a random temp name,
// fsynced, then hard-linked to the final name WITHOUT overwriting, so a reader
// never sees an empty or partial ticket and the first writer wins.
func (d DirTickets) Create(binding string) (uuid.UUID, error) {
	if !bindingName.MatchString(binding) {
		return uuid.Nil, errors.New("binding")
	}
	t := uuid.New()
	nonce := make([]byte, 8)
	if _, e := rand.Read(nonce); e != nil {
		return uuid.Nil, e
	}
	tmp := ".ticket-" + hex.EncodeToString(nonce)
	f, e := d.Root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if e != nil {
		return uuid.Nil, e
	}
	_, we := f.WriteString(t.String())
	se := f.Sync()
	ce := f.Close()
	defer d.Root.Remove(tmp)
	if we != nil || se != nil || ce != nil {
		return uuid.Nil, errors.New("ticket write")
	}
	if e := d.Root.Link(tmp, binding); e != nil {
		if errors.Is(e, fs.ErrExist) { // concurrent creation: the first ticket wins
			t, ok, e := d.Get(binding)
			if e != nil || !ok {
				return uuid.Nil, errors.New("ticket")
			}
			return t, nil
		}
		return uuid.Nil, e
	}
	if dir, e := d.Root.Open("."); e == nil {
		_ = dir.Sync()
		dir.Close()
	}
	return t, nil
}

// Clean removes temp files left by an interrupted Create; run at startup.
func (d DirTickets) Clean() error {
	dir, e := d.Root.Open(".")
	if e != nil {
		return e
	}
	defer dir.Close()
	names, _ := dir.ReadDir(-1)
	for _, n := range names {
		if strings.HasPrefix(n.Name(), ".ticket-") {
			_ = d.Root.Remove(n.Name())
		}
	}
	return nil
}
