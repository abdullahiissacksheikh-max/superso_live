package custody

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/httpingress"
	"superso.io/core/internal/modules/functions/management"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/security"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

type httpAuthProvider struct {
	db             *sql.DB
	key            []byte
	keys, policies int
	onKey          func(context.Context, *sql.Tx, httpingress.SecretScope, int)
	onPolicy       func(context.Context, *sql.Tx, httpingress.SecretScope, int) error
	returned       [][]byte
}

func (p *httpAuthProvider) Database() *sql.DB { return p.db }
func (p *httpAuthProvider) RetainedHTTPWrappingKey(ctx context.Context, tx *sql.Tx, s httpingress.SecretScope) ([]byte, error) {
	p.keys++
	if p.onKey != nil {
		p.onKey(ctx, tx, s, p.keys)
	}
	b := bytes.Clone(p.key)
	p.returned = append(p.returned, b)
	return b, nil
}
func (p *httpAuthProvider) AllowHTTPSecretUse(ctx context.Context, tx *sql.Tx, s httpingress.SecretScope) error {
	p.policies++
	if p.onPolicy != nil {
		return p.onPolicy(ctx, tx, s, p.policies)
	}
	return nil
}

type httpAuthFixture struct {
	db                                                 *sql.DB
	auth                                               *HTTPAuth
	provider                                           *httpAuthProvider
	owner, project, function, trigger, secret, version uuid.UUID
	plain, body                                        []byte
	headers                                            http.Header
}

func newHTTPAuthFixture(t *testing.T) *httpAuthFixture {
	t.Helper()
	db, _ := testutil.New(t)
	for _, m := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(db).Run(context.Background(), m); e != nil {
			t.Fatal(e)
		}
	}
	f := &httpAuthFixture{db: db.DB, plain: bytes.Repeat([]byte("tenant-key-"), 5), body: []byte("not JSON; raw authentication must not parse")}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var x uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&x); e != nil {
			t.Fatal(e)
		}
		return x
	}
	f.owner = id(`INSERT INTO admins(username,email,password_hash,full_name)VALUES('httpauth','httpauth@example.invalid','fixture','Fixture')RETURNING id`)
	f.project = id(`INSERT INTO projects(developer_id,name,slug)VALUES($1,'HTTP auth','http-auth')RETURNING id`, f.owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family)VALUES('http-auth-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node')RETURNING id`)
	f.function = id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state,enabled,policy_epoch)VALUES($1,'development','httpauth',$2,'enabled',true,3)RETURNING id`, f.project, runtime)
	f.secret = id(`INSERT INTO functions_secrets(project_id,environment,name,policy_epoch)VALUES($1,'development','HTTP_KEY',4)RETURNING id`, f.project)
	f.provider = &httpAuthProvider{db: db.DB, key: bytes.Repeat([]byte{17}, 32)}
	c, e := management.NewDedicatedKeys("http-wrap", f.provider.key, bytes.Repeat([]byte{29}, 32))
	if e != nil {
		t.Fatal(e)
	}
	cipher, wrap, nonce, e := c.Seal(context.Background(), security.SecretBinding{ProjectID: f.project, Environment: "development", SecretID: f.secret, Version: 1, KeyID: "http-wrap"}, f.plain)
	if e != nil {
		t.Fatal(e)
	}
	f.version = id(`INSERT INTO functions_secret_versions(project_id,environment,secret_id,number,ciphertext,wrapped_key,key_id,nonce)VALUES($1,'development',$2,1,$3,$4,'http-wrap',$5)RETURNING id`, f.project, f.secret, cipher, wrap, nonce)
	f.trigger = id(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,http_secret_version_id)VALUES($1,'development',$2,'httpauth','signed_http',true,2,$3)RETURNING id`, f.project, f.function, f.version)
	f.auth, e = NewHTTPAuth(db.DB, f.provider, f.provider)
	if e != nil {
		t.Fatal(e)
	}
	f.sign(t, 0)
	t.Cleanup(func() { clear(f.plain); clear(f.provider.key) })
	return f
}
func (f *httpAuthFixture) sign(t *testing.T, offset int64) {
	t.Helper()
	var now time.Time
	if e := f.db.QueryRow(`SELECT clock_timestamp()`).Scan(&now); e != nil {
		t.Fatal(e)
	}
	ts := strconv.FormatInt(now.Unix()+offset, 10)
	event := uuid.NewString()
	m := hmac.New(sha256.New, f.plain)
	m.Write([]byte(ts + "." + event + "."))
	m.Write(f.body)
	f.headers = http.Header{"X-Superso-Timestamp": {ts}, "X-Superso-Event-Id": {event}, "X-Superso-Signature": {hex.EncodeToString(m.Sum(nil))}}
}
func (f *httpAuthFixture) verify(readOnly bool) (out httpingress.Authenticated, err error) {
	err = f.auth.WithTransaction(context.Background(), readOnly, func(ctx context.Context, tx *sql.Tx) error {
		var e error
		out, e = f.auth.VerifyHTTP(ctx, tx, f.trigger, f.headers, f.body)
		return e
	})
	return
}
func (f *httpAuthFixture) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, e := f.db.Exec(q, args...); e != nil {
		t.Fatal(e)
	}
}

func TestHTTPAuthNativeCipherRawHMACAndPinnedRetainedVersion(t *testing.T) {
	f := newHTTPAuthFixture(t)
	out, e := f.verify(true)
	if e != nil {
		t.Fatal(e)
	}
	if out.Scope.ProjectID != f.project || out.Scope.FunctionID != f.function || out.Scope.TriggerID != f.trigger || out.Scope.SecretVersionID != f.version || out.Scope.SecretID != f.secret || out.Scope.SecretVersion != 1 || out.Scope.TriggerRevision != 2 || out.Scope.FunctionPolicyEpoch != 3 || out.Scope.SecretPolicyEpoch != 4 || out.Scope.KeyID != "http-wrap" || out.BodySHA256 != digest(f.body) {
		t.Fatal("wrong detached authority")
	}
	if f.provider.keys != 2 || f.provider.policies < 4 {
		t.Fatal("missing current retained/purpose checks")
	}
	for _, b := range f.provider.returned {
		if !bytes.Equal(b, make([]byte, len(b))) {
			t.Fatal("provider-owned key copy retained")
		}
	}
	// Secret active pointer is not required: this is an explicitly pinned retained
	// version, not implicit adoption of whatever version currently is active.
	if out.EventID == uuid.Nil || out.SignedAt.IsZero() {
		t.Fatal("missing verified event")
	}
}

func TestHTTPAuthRejectsUnavailableNativeAuthority(t *testing.T) {
	for _, name := range []string{"trigger-disabled", "trigger-kind", "function-disabled", "trigger-revision", "trigger-deleted", "secret-revoked", "version-revoked", "purged", "owner-inactive", "project-archived", "deleting", "wrong-aad", "cipher-corrupt", "wrap-corrupt", "wrong-key", "key-denied", "policy-denied", "stale", "future", "bad-signature", "oversize", "unknown-trigger"} {
		t.Run(name, func(t *testing.T) {
			f := newHTTPAuthFixture(t)
			switch name {
			case "trigger-disabled":
				f.exec(t, `UPDATE functions_triggers SET enabled=false WHERE id=$1`, f.trigger)
			case "trigger-kind":
				f.exec(t, `UPDATE functions_triggers SET type='event' WHERE id=$1`, f.trigger)
			case "function-disabled":
				f.exec(t, `UPDATE functions_functions SET enabled=false,state='disabled' WHERE id=$1`, f.function)
			case "trigger-revision":
				f.exec(t, `UPDATE functions_triggers SET revision=0 WHERE id=$1`, f.trigger)
			case "trigger-deleted":
				f.exec(t, `UPDATE functions_triggers SET enabled=false,deleted_at=clock_timestamp() WHERE id=$1`, f.trigger)
			case "secret-revoked":
				f.exec(t, `UPDATE functions_secrets SET revoked=true WHERE id=$1`, f.secret)
			case "version-revoked":
				f.exec(t, `UPDATE functions_secret_versions SET revoked=true WHERE id=$1`, f.version)
			case "purged":
				f.exec(t, `UPDATE functions_secret_versions SET revoked=true,purged_at=clock_timestamp(),ciphertext=NULL,wrapped_key=NULL,nonce=NULL WHERE id=$1`, f.version)
			case "owner-inactive":
				f.exec(t, `UPDATE admins SET status='inactive' WHERE id=$1`, f.owner)
			case "project-archived":
				f.exec(t, `UPDATE projects SET is_archived=true WHERE id=$1`, f.project)
			case "deleting":
				f.exec(t, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state)VALUES($1,'development','internal_project_delete',$1,'pending')`, f.project)
			case "wrong-aad":
				f.exec(t, `UPDATE functions_secret_versions SET number=2 WHERE id=$1`, f.version)
			case "cipher-corrupt":
				f.exec(t, `UPDATE functions_secret_versions SET ciphertext=set_byte(ciphertext,0,(get_byte(ciphertext,0)+1)%256) WHERE id=$1`, f.version)
			case "wrap-corrupt":
				f.exec(t, `UPDATE functions_secret_versions SET wrapped_key=set_byte(wrapped_key,0,0) WHERE id=$1`, f.version)
			case "wrong-key":
				f.provider.key = bytes.Repeat([]byte{1}, 32)
			case "key-denied":
				f.provider.key = nil
			case "policy-denied":
				f.provider.onPolicy = func(context.Context, *sql.Tx, httpingress.SecretScope, int) error { return errors.New("denied") }
			case "stale":
				f.sign(t, -301)
			case "future":
				f.sign(t, 301)
			case "bad-signature":
				f.headers.Set("X-Superso-Signature", string(bytes.Repeat([]byte("0"), 64)))
			case "oversize":
				f.body = bytes.Repeat([]byte("a"), httpingress.MaxBodyBytes+1)
			case "unknown-trigger":
				f.trigger = uuid.New()
			}
			out, e := f.verify(true)
			if e == nil || out != (httpingress.Authenticated{}) {
				t.Fatal("unqualified authentication accepted", e)
			}
		})
	}
}

func TestHTTPAuthCallbackMutationRollsBack(t *testing.T) {
	for _, stage := range []string{"policy", "first-key", "last-key"} {
		for _, field := range []string{"revision", "cipher", "epoch", "secret", "owner"} {
			t.Run(stage+"/"+field, func(t *testing.T) {
				f := newHTTPAuthFixture(t)
				mutate := func(ctx context.Context, tx *sql.Tx) {
					var q string
					var id uuid.UUID
					switch field {
					case "revision":
						q = `UPDATE functions_triggers SET revision=revision+1 WHERE id=$1`
						id = f.trigger
					case "cipher":
						q = `UPDATE functions_secret_versions SET ciphertext=set_byte(ciphertext,0,(get_byte(ciphertext,0)+1)%256) WHERE id=$1`
						id = f.version
					case "epoch":
						q = `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`
						id = f.function
					case "secret":
						q = `UPDATE functions_secrets SET policy_epoch=policy_epoch+1 WHERE id=$1`
						id = f.secret
					case "owner":
						q = `UPDATE admins SET status='inactive' WHERE id=$1`
						id = f.owner
					}
					if _, e := tx.ExecContext(ctx, q, id); e != nil {
						t.Fatal(e)
					}
				}
				if stage == "policy" {
					f.provider.onPolicy = func(c context.Context, x *sql.Tx, _ httpingress.SecretScope, n int) error {
						if n == 1 {
							mutate(c, x)
						}
						return nil
					}
				} else {
					want := 1
					if stage == "last-key" {
						want = 2
					}
					f.provider.onKey = func(c context.Context, x *sql.Tx, _ httpingress.SecretScope, n int) {
						if n == want {
							mutate(c, x)
						}
					}
				}
				if _, e := f.verify(false); e == nil {
					t.Fatal("late mutation accepted")
				}
				f.provider.onPolicy = nil
				f.provider.onKey = nil
				if _, e := f.verify(true); e != nil {
					t.Fatal("hostile mutation committed instead of rolled back", e)
				}
			})
		}
	}
}

func TestHTTPAuthOwnedTransactionLifetimeAndDetachedInputs(t *testing.T) {
	f := newHTTPAuthFixture(t)
	var escaped context.Context
	var escapedTX *sql.Tx
	var other *HTTPAuth
	other, _ = NewHTTPAuth(f.db, f.provider, f.provider)
	if e := f.auth.WithTransaction(context.Background(), true, func(ctx context.Context, tx *sql.Tx) error {
		escaped, escapedTX = ctx, tx
		if _, e := other.VerifyHTTP(ctx, tx, f.trigger, f.headers, f.body); e == nil {
			t.Fatal("foreign auth instance accepted")
		}
		bare, e := f.db.BeginTx(context.Background(), nil)
		if e != nil {
			t.Fatal(e)
		}
		defer bare.Rollback()
		if _, e = f.auth.VerifyHTTP(ctx, bare, f.trigger, f.headers, f.body); e == nil {
			t.Fatal("foreign transaction accepted")
		}
		if _, e = f.auth.VerifyHTTP(context.Background(), tx, f.trigger, f.headers, f.body); e == nil {
			t.Fatal("bare context accepted")
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if _, e = f.auth.VerifyHTTP(cancelled, tx, f.trigger, f.headers, f.body); e == nil {
			t.Fatal("canceled accepted")
		}
		f.provider.onPolicy = func(context.Context, *sql.Tx, httpingress.SecretScope, int) error {
			clear(f.body)
			f.headers.Set("X-Superso-Signature", "mutated")
			return nil
		}
		_, e = f.auth.VerifyHTTP(ctx, tx, f.trigger, f.headers, f.body)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	calls := f.provider.keys
	if _, e := f.auth.VerifyHTTP(escaped, escapedTX, f.trigger, f.headers, f.body); e == nil || f.provider.keys != calls {
		t.Fatal("ended binding reached key custody")
	}
	if e := f.auth.WithTransaction(context.Background(), true, nil); e == nil {
		t.Fatal("nil callback accepted")
	}
}

func TestHTTPAuthTransactionPanicErrorAndConstructorFailClosed(t *testing.T) {
	f := newHTTPAuthFixture(t)
	var nilProvider *httpAuthProvider
	foreign := &httpAuthProvider{db: new(sql.DB)}
	for _, p := range []*httpAuthProvider{nil, nilProvider, foreign} {
		if _, e := NewHTTPAuth(f.db, p, f.provider); e == nil {
			t.Fatal("missing/foreign keys accepted")
		}
		if _, e := NewHTTPAuth(f.db, f.provider, p); e == nil {
			t.Fatal("missing/foreign policy accepted")
		}
	}
	var escaped context.Context
	var tx *sql.Tx
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic not propagated")
			}
		}()
		_ = f.auth.WithTransaction(context.Background(), false, func(c context.Context, x *sql.Tx) error {
			escaped, tx = c, x
			if _, e := x.ExecContext(c, `UPDATE functions_triggers SET revision=99 WHERE id=$1`, f.trigger); e != nil {
				t.Fatal(e)
			}
			panic("trusted fixture panic")
		})
	}()
	if _, e := f.auth.VerifyHTTP(escaped, tx, f.trigger, f.headers, f.body); e == nil {
		t.Fatal("panic binding retained")
	}
	if _, e := f.verify(true); e != nil {
		t.Fatal("panic mutation committed", e)
	}
	sentinel := errors.New("callback failure")
	if e := f.auth.WithTransaction(context.Background(), false, func(c context.Context, x *sql.Tx) error {
		_, e := x.ExecContext(c, `UPDATE functions_triggers SET revision=99 WHERE id=$1`, f.trigger)
		if e != nil {
			return e
		}
		return sentinel
	}); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
	if _, e := f.verify(true); e != nil {
		t.Fatal("error mutation committed", e)
	}
}

func TestHTTPAuthConcurrentCommittedRevocationBeforeKeyUse(t *testing.T) {
	f := newHTTPAuthFixture(t)
	entered, resume := make(chan struct{}), make(chan struct{})
	f.provider.onPolicy = func(context.Context, *sql.Tx, httpingress.SecretScope, int) error {
		close(entered)
		<-resume
		return nil
	}
	done := make(chan error, 1)
	go func() { _, err := f.verify(true); done <- err }()
	select {
	case <-entered:
	case err := <-done:
		t.Fatal("did not reach current purpose policy", err)
	case <-time.After(5 * time.Second):
		t.Fatal("policy did not start")
	}
	_, err := f.db.Exec(`UPDATE functions_secret_versions SET revoked=true WHERE id=$1`, f.version)
	close(resume)
	if err != nil {
		t.Fatal(err)
	}
	if err = <-done; err == nil || f.provider.keys != 0 {
		t.Fatal("committed revocation reached key custody", err)
	}
}

func TestHTTPAuthRawBoundAndLateKeyPolicy(t *testing.T) {
	f := newHTTPAuthFixture(t)
	f.body = bytes.Repeat([]byte("x"), httpingress.MaxBodyBytes)
	f.sign(t, 0)
	if _, err := f.verify(true); err != nil {
		t.Fatal("exact existing raw limit rejected", err)
	}
	f.body[0] = 'y'
	if _, err := f.verify(true); !errors.Is(err, httpingress.ErrUnauthenticated) {
		t.Fatal("changed exact raw bytes accepted", err)
	}
	f.sign(t, 0)
	f.provider.keys = 0
	f.provider.onKey = func(_ context.Context, _ *sql.Tx, _ httpingress.SecretScope, n int) {
		if n == 2 {
			f.provider.key = bytes.Repeat([]byte{19}, 32)
		}
	}
	if _, err := f.verify(true); err == nil {
		t.Fatal("retained wrapping key changed during authentication")
	}
	f.provider.onKey = nil
	f.provider.key = bytes.Repeat([]byte{17}, 32)
	f.provider.policies = 0
	f.provider.onPolicy = func(_ context.Context, _ *sql.Tx, _ httpingress.SecretScope, n int) error {
		if n == 4 {
			return errors.New("late purpose revocation")
		}
		return nil
	}
	if _, err := f.verify(true); err == nil {
		t.Fatal("late HTTP-purpose revocation accepted")
	}
}
