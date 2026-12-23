//go:build linux

package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
	"superso.io/core/internal/modules/functions/artifact"
	bp "superso.io/core/internal/modules/functions/buildplane"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

const intakeUnit = "/run/credentials/superso-artifact-intake.service"
const root = "/run/superso-artifact-review"

type intakeConfig struct {
	Public   config
	CoreUID  uint32
	Observer ed25519.PublicKey
}

func (p intakeConfig) valid() bool {
	c := p.Public
	if !c.separate() || p.CoreUID == 0 || int(p.CoreUID) == os.Geteuid() || !validKey(p.Observer) || (c.Stage != "staging" && c.Stage != "development" && c.Stage != "production") {
		return false
	}
	for _, k := range []ed25519.PublicKey{c.Scanner, c.Reviewer, c.Manifest, c.Gateway, c.Verifier} {
		if bytes.Equal(k, p.Observer) {
			return false
		}
	}
	return true
}

// The spool is private tmpfs. Only the host supervisor receives a complete
// request. The API never sees any operator signing seed.
func receive(c io.Reader, p intakeConfig, dir string) (sp.ReviewRequest, error) {
	var r sp.ReviewRequest
	var prefix [4]byte
	if _, e := io.ReadFull(c, prefix[:]); e != nil {
		return r, denied
	}
	n := binary.BigEndian.Uint32(prefix[:])
	if n == 0 || n > 256<<10 {
		return r, denied
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(c, b); e != nil || !exact(b, &r) {
		return r, denied
	}
	i := r.Identity
	if r.Schema != sp.ReviewProtocol || r.Deployment != p.Public.Deployment || i.Stage != p.Public.Stage || !sp.StageEnvironment(i.Stage, i.Environment) || i.SizeBytes < 1 || i.SizeBytes > artifact.MaxArtifactBytes || r.SourceBytes < 1 || r.SourceBytes > artifact.MaxSourceBytes || !time.Now().Before(i.Deadline) {
		return r, denied
	}
	var obj bp.ObjectReceipt
	if !signed(r.Object, p.Public.GatewayID, objectDomain, p.Public.Gateway, &obj) || !matchesObject(obj, i, time.Now()) {
		return r, denied
	}
	f, e := os.OpenFile(filepath.Join(dir, "input"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0400)
	if e != nil {
		return r, denied
	}
	defer f.Close()
	for _, v := range []struct {
		n   int64
		sum string
	}{{r.SourceBytes, i.SourceSHA256}, {i.SizeBytes, i.ArtifactSHA256}} {
		h := sha256.New()
		if _, e = io.CopyN(io.MultiWriter(h, f), c, v.n); e != nil || hex.EncodeToString(h.Sum(nil)) != v.sum {
			return r, denied
		}
	}
	if cnt, e := io.Copy(io.Discard, io.LimitReader(c, 1)); cnt != 0 || e != nil {
		return r, denied
	}
	if f.Close() != nil {
		return r, denied
	}
	raw, e := json.Marshal(r.Object)
	if e != nil || os.WriteFile(filepath.Join(dir, "object.json"), raw, 0400) != nil || os.WriteFile(filepath.Join(dir, "request.json"), b, 0400) != nil {
		return r, denied
	}
	return r, nil
}
func observed(p intakeConfig, r sp.ReviewRequest, b []byte, now int64) bool {
	var env sp.Envelope
	if len(b) > 32<<10 || !exact(b, &env) {
		return false
	}
	s := env.Statement
	raw, e := json.Marshal(s)
	if e != nil || s.Deployment != r.Deployment.String() || s.Purpose != "artifact-review" || s.Challenge != "" || s.Binding != digest(r.Identity) || s.Issued > now || s.Expires <= now || s.Expires-s.Issued > 60 || s.Issued <= 0 || s.Expires > r.Identity.Deadline.Unix() || !ed25519.Verify(p.Observer, append([]byte(sp.Domain), raw...), env.Signature) {
		return false
	}
	var result review
	return exact(s.Result, &result) && digest(result.Identity) == s.Binding && result.Scan.KeyID == p.Public.ScannerID && result.Seal.ManifestKeyID == p.Public.ManifestID && result.Seal.Verification.KeyID == p.Public.VerifierID
}
func handle(c *net.UnixConn, p intakeConfig, spool, proofs string) {
	defer c.Close()
	end := time.Now().Add(38 * time.Second)
	if !sp.ReviewPeer(c, p.CoreUID) || c.SetDeadline(end) != nil {
		return
	}
	tmp, e := os.MkdirTemp(spool, ".incoming-")
	if e != nil {
		return
	}
	defer os.RemoveAll(tmp)
	r, e := receive(c, p, tmp)
	if e != nil {
		return
	}
	if r.Identity.Deadline.Before(end) {
		end = r.Identity.Deadline
	}
	id := digest(r)
	target := filepath.Join(spool, "pending-"+id)
	if !time.Now().Before(end) || unix.Renameat2(unix.AT_FDCWD, tmp, unix.AT_FDCWD, target, unix.RENAME_NOREPLACE) != nil {
		return
	}
	defer os.RemoveAll(target)
	name := filepath.Join(proofs, "artifact-review-"+digest(r.Identity)+".json")
	for time.Now().Before(end) {
		f, e := os.OpenFile(name, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
		if e == nil {
			st, e := f.Stat()
			if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 {
				f.Close()
				return
			}
			b, e := io.ReadAll(io.LimitReader(f, (32<<10)+1))
			f.Close()
			if e == nil && observed(p, r, b, time.Now().Unix()) {
				io.WriteString(c, id+"\n")
				return
			}
		} else if !os.IsNotExist(e) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
func intake() error {
	var p intakeConfig
	files, e := os.ReadDir(intakeUnit)
	if e != nil || len(files) != 1 || !exact(read(intakeUnit, "intake.json", 1<<20), &p) || !p.valid() {
		return denied
	}
	spool := root + "/private"
	var fs unix.Statfs_t
	if unix.Statfs(root, &fs) != nil || fs.Type != unix.TMPFS_MAGIC || os.Mkdir(spool, 0700) != nil {
		return denied
	}
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: sp.ReviewSocket, Net: "unix"})
	if e != nil {
		return denied
	}
	defer l.Close()
	if os.Chmod(sp.ReviewSocket, 0660) != nil {
		return denied
	}
	for {
		c, e := l.AcceptUnix()
		if e != nil {
			return denied
		}
		handle(c, p, spool, root+"/receipts")
	}
}
