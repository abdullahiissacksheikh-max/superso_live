package service

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
)

func TestSecretCipher(t *testing.T) {
	c, err := NewSecretCipher("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		t.Fatal(err)
	}
	id, pid := uuid.New(), uuid.New()
	plain := "sp_test_0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKL"
	hash := hashKey(plain)
	a, err := c.encrypt(id, pid, hash, plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.encrypt(id, pid, hash, plain)
	if err != nil || bytes.Equal(a, b) || bytes.Contains(a, []byte(plain)) {
		t.Fatal("encryption must use fresh nonce without plaintext")
	}
	got, err := c.decrypt(id, pid, hash, a)
	if err != nil || got != plain {
		t.Fatal("round trip failed")
	}
	wrong, _ := NewSecretCipher("YWJjZGVmMDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODk=")
	damaged := append([]byte(nil), a...)
	damaged[len(damaged)-1] ^= 1
	badVersion := append([]byte(nil), a...)
	badVersion[0] = 2
	badNonce := append([]byte(nil), a...)
	badNonce[1] ^= 1
	for _, tc := range []struct {
		c       *SecretCipher
		id, pid uuid.UUID
		hash    string
		blob    []byte
	}{
		{c, uuid.New(), pid, hash, a}, {c, id, uuid.New(), hash, a}, {c, id, pid, hash + "x", a},
		{c, id, pid, hash, damaged}, {c, id, pid, hash, badVersion}, {c, id, pid, hash, badNonce}, {wrong, id, pid, hash, a}, {nil, id, pid, hash, a}, {c, id, pid, hash, []byte{1}},
	} {
		if _, err := tc.c.decrypt(tc.id, tc.pid, tc.hash, tc.blob); err == nil {
			t.Fatal("invalid secret envelope accepted")
		}
	}
}
func TestSecretCipherConfiguration(t *testing.T) {
	c, err := NewSecretCipher("")
	if err != nil || c != nil {
		t.Fatal("missing config must disable cipher")
	}
	for _, v := range []string{"plaintext-password", "YQ==", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZQ=="} {
		if _, err := NewSecretCipher(v); err == nil {
			t.Fatal("invalid config accepted")
		}
	}
	if _, err := c.encrypt(uuid.New(), uuid.New(), "hash", "secret"); err == nil {
		t.Fatal("missing config must fail closed")
	}
}
