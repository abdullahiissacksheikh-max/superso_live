package model

// CanonicalPhone accepts internationally qualified phone numbers and removes
// only visual separators. National numbers have no unambiguous country code,
// so callers must use existing exact legacy identities or supply an E.164
// number for any new contact. The result is at most 15 digits after '+'.
func CanonicalPhone(raw string) (string, bool) {
	if len(raw) < 3 || len(raw) > 64 || raw[0] != '+' {
		return "", false
	}
	buf := make([]byte, 0, len(raw))
	buf = append(buf, '+')
	for i := 1; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c >= '0' && c <= '9':
			buf = append(buf, c)
		case c == ' ' || c == '-' || c == '(' || c == ')' || c == '.':
			// Formatting does not change the identity or destination.
		default:
			return "", false
		}
	}
	if len(buf) < 3 || len(buf) > 16 || buf[1] == '0' {
		return "", false
	}
	return string(buf), true
}
