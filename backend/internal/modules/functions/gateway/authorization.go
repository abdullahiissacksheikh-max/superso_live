package gateway

import "os"

// CheckedObject applies the exact rules and conservative physical bound
// used by Put. It does not grant storage or identify a caller.
func CheckedObject(s ObjectSpec) (ObjectSpec, int64, error) {
	b, e := canonical(s)
	if e != nil {
		return ObjectSpec{}, 0, e
	}
	return b, cipherBound(b), nil
}

// OpenPrivateRoot pins the same directory identity used by custody policy.
// The caller must separately verify its approved stage and fingerprint.
func OpenPrivateRoot(path string) (*os.Root, string, error) { return privateRoot(path) }
