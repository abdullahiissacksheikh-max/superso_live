package netguard

import "testing"

func TestPublicAddressOnly(t *testing.T) {
	for _, address := range []string{"127.0.0.1:9000", "10.0.0.5:443", "192.168.1.1:80", "169.254.169.254:80",
		"100.64.0.1:443", "0.0.0.0:80", "[::1]:443", "[::ffff:127.0.0.1]:443", "[fd00::1]:443", "[fe80::1]:443"} {
		if PublicAddressOnly("tcp", address, nil) == nil {
			t.Errorf("%s was allowed", address)
		}
	}
	for _, address := range []string{"1.1.1.1:443", "[2606:4700:4700::1111]:443"} {
		if err := PublicAddressOnly("tcp", address, nil); err != nil {
			t.Errorf("%s was refused: %v", address, err)
		}
	}
}
