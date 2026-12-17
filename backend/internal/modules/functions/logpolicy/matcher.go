// Package logpolicy resolves only pinned current tenant redaction material.
// Literal matching is best effort; encoded/transformed secret exfiltration is
// outside its guarantee and never represented as sandbox confidentiality.
package logpolicy

import (
	"bytes"
	"errors"
	"unicode/utf8"
)

var ErrUnavailable = errors.New("current log redaction policy unavailable")

const maxPatterns = 70
const maxPatternBytes = 96 << 10

// Matcher is a bounded literal scanner, not authorization or a qualified policy.
// Only Store-produced Snapshot carries a current pinned policy fingerprint.
type Matcher struct {
	patterns  [][]byte
	longest   int
	destroyed bool
}

func newMatcher(patterns [][]byte) (*Matcher, error) {
	m := &Matcher{longest: 1}
	total := 0
	if len(patterns) > maxPatterns {
		return nil, ErrUnavailable
	}
	for _, p := range patterns {
		if len(p) == 0 || len(p) > 16384 || !utf8.Valid(p) {
			m.Destroy()
			return nil, ErrUnavailable
		}
		total += len(p)
		if total > maxPatternBytes {
			m.Destroy()
			return nil, ErrUnavailable
		}
		m.patterns = append(m.patterns, bytes.Clone(p))
		if len(p) > m.longest {
			m.longest = len(p)
		}
	}
	return m, nil
}
func (m *Matcher) Destroy() {
	if m == nil {
		return
	}
	for _, p := range m.patterns {
		clear(p)
	}
	m.patterns = nil
	m.destroyed = true
}

// Validate additionally rejects partial secret fragments at chunk boundaries.
// This conservative false-positive policy prevents a raw literal secret being
// reconstructed by joining individually acknowledged chunks.
func (m *Matcher) Validate(raw []byte) error {
	if m == nil || m.destroyed || len(raw) == 0 || len(raw) > 64<<10 || !utf8.Valid(raw) {
		return ErrUnavailable
	}
	for _, p := range m.patterns {
		if bytes.Contains(raw, p) {
			return ErrUnavailable
		}
		limit := len(p) - 1
		if limit > len(raw) {
			limit = len(raw)
		}
		if limit > 0 && (overlap(raw[len(raw)-limit:], p[:len(p)-1]) || overlap(p[1:], raw[:limit])) {
			return ErrUnavailable
		}
	}
	return nil
}

// Prefix consumes only input positions with complete lookahead, preserving the
// longest literal overlap and UTF-8 tail. Matches are removed, not replaced by a
// magic marker that could itself equal a secret. Output is rescanned by Validate
// before admission; concatenation-created matches therefore fail closed.
func (m *Matcher) Prefix(raw []byte, final bool) ([]byte, int, error) {
	if m == nil || m.destroyed || len(raw) > 64<<10 {
		return nil, 0, ErrUnavailable
	}
	out := make([]byte, 0, len(raw))
	i := 0
	look := m.longest
	if look < utf8.UTFMax {
		look = utf8.UTFMax
	}
	for i < len(raw) {
		if !final && len(raw)-i < look {
			break
		}
		longest := 0
		for _, p := range m.patterns {
			if len(p) > longest && bytes.HasPrefix(raw[i:], p) {
				longest = len(p)
			}
		}
		if longest > 0 {
			i += longest
			continue
		}
		if !utf8.FullRune(raw[i:]) {
			if !final {
				break
			}
			clear(out)
			return nil, 0, ErrUnavailable
		}
		r, n := utf8.DecodeRune(raw[i:])
		if r == utf8.RuneError && n == 1 {
			clear(out)
			return nil, 0, ErrUnavailable
		}
		out = append(out, raw[i:i+n]...)
		i += n
	}
	return out, i, nil
}

// Linear bounded KMP suffix/prefix overlap; no quadratic partial-secret scans.
func overlap(a, b []byte) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	prefix := make([]int, len(b))
	for i, j := 1, 0; i < len(b); i++ {
		for j > 0 && b[i] != b[j] {
			j = prefix[j-1]
		}
		if b[i] == b[j] {
			j++
		}
		prefix[i] = j
	}
	matched := 0
	for _, c := range a {
		if matched == len(b) {
			matched = prefix[matched-1]
		}
		for matched > 0 && c != b[matched] {
			matched = prefix[matched-1]
		}
		if c == b[matched] {
			matched++
		}
	}
	return matched > 0
}

// NewLiteralMatcher constructs only a scanner for local composition/tests. It
// performs no SQL authorization, key resolution or capture qualification.
func NewLiteralMatcher(patterns [][]byte) (*Matcher, error) { return newMatcher(patterns) }
