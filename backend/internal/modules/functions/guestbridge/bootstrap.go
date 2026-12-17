package guestbridge

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"os"
	"regexp"
	"strings"
	fn "superso.io/core/internal/modules/functions/runtime"
	"unicode/utf8"
)

// Settings identifies the immutable nonsecret configuration and assigned
// versions. Its digest, never a secret digest, is signed at issuance.
type Settings struct {
	Variables map[string]string    `json:"variables"`
	Versions  map[string]uuid.UUID `json:"versions"`
}
type Material struct {
	Settings Settings          `json:"settings"`
	Values   map[string][]byte `json:"values"`
	Nonce    string            `json:"nonce"`
}
type MaterialProvider interface {
	ResolveGuest(context.Context, Binding) (*Material, error)
}

func (m Material) String() string   { return "guest material [redacted]" }
func (m Material) GoString() string { return m.String() }
func (m *Material) Destroy() {
	if m != nil {
		for k, v := range m.Values {
			clear(v)
			delete(m.Values, k)
		}
	}
}

var alias = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

func validAlias(s string) bool { return alias.MatchString(s) && !strings.HasPrefix(s, "SUPERSO_") }
func (s Settings) Digest() (string, error) {
	if s.Variables == nil || s.Versions == nil || len(s.Variables) > 50 || len(s.Versions) > 20 {
		return "", ErrProtocol
	}
	for name, v := range s.Variables {
		if !validAlias(name) || !utf8.ValidString(v) || len(v) > 4096 || strings.IndexByte(v, 0) >= 0 {
			return "", ErrProtocol
		}
	}
	for name, v := range s.Versions {
		if _, dup := s.Variables[name]; dup || !validAlias(name) || v == uuid.Nil {
			return "", ErrProtocol
		}
	}
	raw, _ := json.Marshal(s.Variables)
	if len(raw) > 32768 {
		return "", ErrProtocol
	}
	raw, _ = json.Marshal(s)
	return sha(raw), nil
}
func (m *Material) valid(b Binding) bool {
	if m == nil || b.Kind != "execution" || b.Nonce != m.Nonce || !digest(b.Nonce) || m.Values == nil || len(m.Values) != len(m.Settings.Versions) {
		return false
	}
	id, e := m.Settings.Digest()
	if e != nil || id != b.SettingsSHA256 {
		return false
	}
	n := 0
	for name := range m.Settings.Versions {
		v := m.Values[name]
		if len(v) == 0 || len(v) > 16384 || !utf8.Valid(v) {
			return false
		}
		n += len(v)
	}
	return n <= 65536
}
func (h *Host) bootstrap(ctx context.Context, w io.ReadWriter, b Binding) error {
	req, err := readOne(w)
	var nonce string
	if err != nil || json.Unmarshal(req, &nonce) != nil || nonce != b.Nonce || !digest(nonce) || b.Kind != "execution" {
		return ErrProtocol
	}
	provider, ok := h.Broker.(MaterialProvider)
	if !ok || h.Guard.CheckCurrent(ctx, b) != nil {
		return ErrUnavailable
	}
	m, e := provider.ResolveGuest(ctx, b)
	defer m.Destroy()
	if e != nil || !m.valid(b) || h.Guard.CheckCurrent(ctx, b) != nil || ctx.Err() != nil {
		return ErrUnavailable
	}
	raw, e := json.Marshal(m)
	defer clear(raw)
	if e != nil {
		return ErrProtocol
	}
	return fn.WriteFrame(w, raw)
}

// Called only by the verified single-use guest agent, before adapter start.
// Handler-controlled variables never enter the loader environment.
func receiveSettings(r io.ReadWriter, b Binding, root *os.Root) error {
	if b.Kind != "execution" || !digest(b.Nonce) || writeJSON(r, b.Nonce) != nil {
		return ErrProtocol
	}
	var m Material
	defer m.Destroy()
	raw, e := readOne(r)
	defer clear(raw)
	if e != nil || root == nil || exact(raw, &m, "settings", "values", "nonce") != nil || !m.valid(b) {
		return ErrProtocol
	}
	write := func(name string, v []byte) error {
		f, e := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0400)
		if e != nil {
			return ErrUnavailable
		}
		n, e := f.Write(v)
		if closeErr := f.Close(); e != nil || n != len(v) || closeErr != nil {
			return ErrUnavailable
		}
		return nil
	}
	vars, _ := json.Marshal(m.Settings.Variables)
	if write("variables.json", vars) != nil {
		return ErrUnavailable
	}
	for name, v := range m.Values {
		if write("secrets/"+name, v) != nil {
			return ErrUnavailable
		}
	}
	return nil
}

func boundedSettings(ctx context.Context, c ControlConn, b Binding, root *os.Root) error {
	if ctx.Err() != nil || c.SetDeadline(b.Deadline) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	err := receiveSettings(c, b, root)
	if !stop() || ctx.Err() != nil {
		return ErrUnavailable
	}
	return err
}
