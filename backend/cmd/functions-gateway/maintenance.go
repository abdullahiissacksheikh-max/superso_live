package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/custody"
	g "superso.io/core/internal/modules/functions/gateway"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

var errRetained = errors.New("young object retained")

// A different service identity supplies the approved digest. Nothing on the
// data RPC path can select this command or mount this profile.
type maintenanceProfile struct {
	Stage, Directory, Journal, Socket, Role, Database string
	Inventory, Policy, Receipt                        ed25519.PublicKey
	Wrap, JournalSeed                                 []byte
	Permit                                            custody.MaintenancePermit
	Signature                                         []byte
	Scan, Target                                      g.Signed
}
type gate struct {
	*maintenanceProfile
	db        *sql.DB
	path, pin string
}

func readPinned(path, pin string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, g.ErrDenied
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 64<<10 {
		return nil, g.ErrDenied
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, g.ErrDenied
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !os.SameFile(info, st) || st.Mode().Perm()&0077 != 0 {
		return nil, g.ErrDenied
	}
	data, e := io.ReadAll(io.LimitReader(f, (64<<10)+1))
	sum := sha256.Sum256(data)
	if e != nil || len(data) > 64<<10 || hex.EncodeToString(sum[:]) != pin {
		clear(data)
		return nil, g.ErrDenied
	}
	return data, nil
}

func (a gate) current(ctx context.Context) bool {
	if ctx.Err() != nil || !time.Now().Before(a.Permit.Expires) {
		return false
	}
	raw, e := readPinned(a.path, a.pin)
	clear(raw)
	return e == nil
}

func (a gate) Database() *sql.DB { return a.db }
func (a gate) AuthorizeGatewayReference(ctx context.Context, tx *sql.Tx, obs g.ObjectObservation) error {
	if tx == nil || obs != a.Permit.Observation || !a.current(ctx) {
		return g.ErrDenied
	}
	var ok bool
	if tx.QueryRowContext(ctx, "SELECT current_database()=$1 AND current_user=$2 AND inet_server_addr() IS NULL AND NOT pg_is_in_recovery()", a.maintenanceProfile.Database, a.Role).Scan(&ok) != nil || !ok {
		return g.ErrDenied
	}
	return nil
}

func (a gate) Attest(ctx context.Context, op string, s g.ObjectSpec, _ g.Host) (g.Signed, error) {
	if a.current(ctx) {
		if op == "reconcile" && s == (g.ObjectSpec{}) {
			return a.Scan, nil
		}
		if op == "reconcile-object" && s == a.Permit.Observation.Object {
			return a.Target, nil
		}
	}
	return g.Signed{}, g.ErrDenied
}

func (a gate) Allow(ctx context.Context, id string, s g.ObjectSpec, purpose string) error {
	if a.current(ctx) && (id == "vault" && purpose == "object-metadata" && s == (g.ObjectSpec{}) ||
		id == "vault" && purpose == "object-key" && s == a.Permit.Observation.Object ||
		id == "journal" && purpose == "superso.functions.object-erasure/1" && s == (g.ObjectSpec{})) {
		return nil
	}
	return g.ErrDenied
}

// This process has no key for signing publication receipts.
func (gate) Sign(context.Context, string, []byte) (g.Signed, error) { return g.Signed{}, g.ErrDenied }

func reconcile(ctx context.Context, path, pin, expected, state string) error {
	raw, e := readPinned(path, pin)
	if e != nil {
		return e
	}
	defer clear(raw)
	var p maintenanceProfile
	if json.Unmarshal(raw, &p) != nil {
		return g.ErrDenied
	}
	defer clear(p.Wrap)
	defer clear(p.JournalSeed)
	canonical, e := json.Marshal(p)
	defer clear(canonical)
	if e != nil || !bytes.Equal(raw, canonical) || p.Stage != expected || p.Stage != "development" && p.Stage != "staging" && p.Stage != "production" ||
		!sp.StageEnvironment(p.Stage, p.Permit.Observation.Object.Environment) || p.Role == "" || p.Database == "" ||
		!filepath.IsAbs(p.Socket) || strings.ContainsAny(p.Socket, ",\x00") || len(p.JournalSeed) != 32 {
		return g.ErrDenied
	}
	now := time.Now()
	permit := p.Permit
	msg, e := permit.Statement()
	if e != nil || len(p.Inventory) != 32 || !ed25519.Verify(p.Inventory, msg, p.Signature) ||
		permit.Issued.After(now) || permit.Expires.Sub(permit.Issued) > time.Minute || permit.Expires.Sub(now) < 5*time.Second ||
		permit.Admissions == nil || *permit.Admissions != 0 || permit.Leases == nil || *permit.Leases != 0 {
		return g.ErrDenied
	}
	journal := ed25519.NewKeyFromSeed(p.JournalSeed)
	defer clear(journal)
	pub := journal.Public().(ed25519.PublicKey)
	seen := map[string]bool{string(make([]byte, 32)): true}
	for _, b := range [][]byte{p.Wrap, p.JournalSeed, pub, p.Inventory, p.Policy, p.Receipt} {
		if len(b) != 32 || seen[string(b)] {
			return g.ErrDenied
		}
		seen[string(b)] = true
	}
	for _, pair := range os.Environ() {
		if strings.HasPrefix(pair, "PG") {
			return g.ErrDenied
		}
	}
	// Local peer/trust socket only. No ambient service file or network fallback.
	params := url.Values{"host": {p.Socket}, "port": {"5432"}, "dbname": {p.Database}, "user": {p.Role}, "sslmode": {"disable"}, "passfile": {"/dev/null"}, "connect_timeout": {"3"}}
	cfg, e := pgx.ParseConfig("postgres:///?" + params.Encode())
	if e != nil || cfg.Host != p.Socket || cfg.User != p.Role || cfg.Database != p.Database || cfg.Password != "" || len(cfg.Fallbacks) != 0 {
		return g.ErrDenied
	}
	db := stdlib.OpenDB(*cfg)
	defer db.Close()
	db.SetMaxOpenConns(1)
	a := gate{&p, db, path, pin}
	ctx, cancel := context.WithDeadline(ctx, permit.Expires)
	defer cancel()
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return g.ErrUnavailable
	}
	err := a.AuthorizeGatewayReference(ctx, tx, permit.Observation)
	if tx.Rollback() != nil || err != nil {
		return g.ErrDenied
	}
	if state != "" {
		release, err := consume(state, permit.Issued)
		if err != nil {
			return err
		}
		defer release()
	}
	vault, e := g.NewAESVault("vault", map[string][]byte{"vault": p.Wrap}, a)
	if e != nil {
		return e
	}
	j, e := g.NewEdSigner("journal", journal, a)
	if e != nil {
		return e
	}
	opts := g.Options{Directory: p.Directory, RevocationDirectory: p.Journal, Policy: a, PolicyKeys: map[string]ed25519.PublicKey{"policy": p.Policy}, Signer: a, SignerKeys: map[string]ed25519.PublicKey{"receipt": p.Receipt}, JournalSigner: j, JournalKeys: map[string]ed25519.PublicKey{"journal": pub}, Vault: vault}
	result, e := custody.ReconcileApproved(ctx, db, a, p.Inventory, permit, p.Signature, opts, g.ReconcileOptions{Limit: 1})
	if e != nil || result.Scanned != 1 || result.Unreconciled != 0 || result.PendingPhysical != 0 {
		return g.ErrUnavailable
	}
	if result.Young == 1 {
		return errRetained
	}
	if result.Settled != 1 {
		return g.ErrUnavailable
	}
	return nil
}
