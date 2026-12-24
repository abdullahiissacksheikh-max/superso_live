package observer

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// SCRAMVerifier derives a PostgreSQL SCRAM-SHA-256 verifier (RFC 5802/7677,
// PostgreSQL's stored format) OUTSIDE the database (G2). Only this verifier
// ever reaches SQL; the plaintext stays in the observer's credential file.
func SCRAMVerifier(password string, salt []byte, iterations int) (string, error) {
	if len(password) < 16 || len(password) > 1024 || strings.ContainsAny(password, "\x00\r\n") || len(salt) < 16 || iterations < 4096 {
		return "", errors.New("scram parameters")
	}
	salted, e := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if e != nil {
		return "", e
	}
	mac := func(key []byte, msg string) []byte {
		h := hmac.New(sha256.New, key)
		h.Write([]byte(msg))
		return h.Sum(nil)
	}
	client := mac(salted, "Client Key")
	stored := sha256.Sum256(client)
	server := mac(salted, "Server Key")
	b := base64.StdEncoding.EncodeToString
	return fmt.Sprintf("SCRAM-SHA-256$%d:%s$%s:%s", iterations, b(salt), b(stored[:]), b(server)), nil
}

// NewSCRAMVerifier uses a fresh 16-byte salt and PostgreSQL's default 4096 rounds.
func NewSCRAMVerifier(password string) (string, error) {
	salt := make([]byte, 16)
	if _, e := rand.Read(salt); e != nil {
		return "", e
	}
	return SCRAMVerifier(password, salt, 4096)
}

var scramFormat = func(v string) bool {
	return strings.HasPrefix(v, "SCRAM-SHA-256$4096:") && !strings.ContainsAny(v, "'\\\n\r")
}
