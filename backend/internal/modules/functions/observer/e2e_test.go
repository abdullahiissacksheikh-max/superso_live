package observer

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// TestEndToEndWithRealAuthority builds the real functions-authority binary,
// runs it with the spool enabled, and proves: a peer decision is denied and
// offered; this observer verifies and publishes a record; the same request
// is then answered with a valid issuer signature; stopping the observer and
// unlinking the record denies again (kill switch).
func TestEndToEndWithRealAuthority(t *testing.T) {
	mod, e := exec.Command("go", "env", "GOMOD").Output()
	if e != nil {
		t.Fatal(e)
	}
	base, e := os.MkdirTemp("/tmp", "obs-e2e-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(base) })
	bin := filepath.Join(base, "functions-authority")
	build := exec.Command("go", "build", "-o", bin, "./cmd/functions-authority")
	build.Dir = filepath.Dir(strings.TrimSpace(string(mod)))
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, e := build.CombinedOutput(); e != nil {
		t.Fatal(string(out))
	}
	for _, d := range []string{"records", "spool", "sock"} {
		if e := os.Mkdir(filepath.Join(base, d), 0o700); e != nil {
			t.Fatal(e)
		}
	}
	observerPub, observerSeed, _ := ed25519.GenerateKey(nil)
	_, issuer, _ := ed25519.GenerateKey(nil)
	deployment := uuid.New()
	sock := filepath.Join(base, "sock", "a.sock")
	profile := struct {
		Spool, Stage, Role, Socket, Directory string
		Deployment                            uuid.UUID
		Observer                              ed25519.PublicKey
		Seed                                  []byte
	}{filepath.Join(base, "spool"), "staging", "physical", sock, filepath.Join(base, "records"), deployment, observerPub, issuer.Seed()}
	raw, _ := json.Marshal(profile)
	path := filepath.Join(base, "profile.json")
	if e := os.WriteFile(path, raw, 0o600); e != nil {
		t.Fatal(e)
	}
	pin := sha256.Sum256(raw)
	check := exec.Command(bin, "check", path, hex.EncodeToString(pin[:]))
	if out, e := check.CombinedOutput(); e != nil {
		t.Fatal("authority check refused the spool profile:", e, string(out))
	}
	cmd := exec.Command(bin, "run", path, hex.EncodeToString(pin[:]))
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	for i := 0; i < 100; i++ {
		if _, e := os.Stat(sock); e == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	fx := newFixture(t)
	fx.o.Seed, fx.o.Manifest.Deployment, fx.o.Now = observerSeed, deployment, time.Now
	fx.o.Manifest.NotAfter = time.Now().Add(time.Hour).Unix()
	offer := fx.peerOffer(fx.peer(), "python-v1")
	ask := func() []byte {
		c, e := net.Dial("unix", sock)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		q, _ := json.Marshal(sp.Request{Deployment: deployment.String(), Purpose: "peer", Binding: offer.Binding, Challenge: uuid.NewString(), Subject: offer.Subject})
		c.Write(q)
		c.SetReadDeadline(time.Now().Add(3 * time.Second))
		b, _ := io.ReadAll(c)
		return b
	}
	if b := ask(); len(b) != 0 {
		t.Fatal("authority answered without an observer record")
	}
	spool, _ := os.OpenRoot(filepath.Join(base, "spool"))
	records, _ := os.OpenRoot(filepath.Join(base, "records"))
	defer spool.Close()
	defer records.Close()
	fx.o.Out = Dir{Spool: spool, Records: records}
	signed, refused, e := fx.o.Once(context.Background())
	if e != nil || signed != 1 || refused != 0 {
		t.Fatal("observer pass", signed, refused, e)
	}
	reply := ask()
	var env sp.Envelope
	if json.Unmarshal(reply, &env) != nil || env.Statement.Purpose != "peer" || env.Statement.Binding != offer.Binding {
		t.Fatal("authority reply after observer record:", string(reply))
	}
	body, _ := json.Marshal(env.Statement)
	if !ed25519.Verify(issuer.Public().(ed25519.PublicKey), append([]byte(sp.Domain), body...), env.Signature) {
		t.Fatal("issuer signature")
	}
	// Kill switch: stop issuing and unlink the record; the next decision is denied.
	if e := records.Remove("peer-" + offer.Binding + ".json"); e != nil {
		t.Fatal(e)
	}
	if b := ask(); len(b) != 0 {
		t.Fatal("decision survived record withdrawal")
	}
	// A revoked worker is refused by the observer even with a fresh offer.
	fx.f.active = false
	if n, _, _ := fx.o.Once(context.Background()); n != 0 {
		t.Fatal("observer signed for a revoked worker")
	}
}
