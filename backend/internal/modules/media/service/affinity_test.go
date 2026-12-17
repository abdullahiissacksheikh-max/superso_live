package service

import "testing"

func TestOwnerRouteTable(t *testing.T) {
	for _, v := range []string{"p=example.invalid:8000", "p=10.0.0.1:8000", "p=127.0.0.1:80", "p=127.0.0.1:8101,p=127.0.0.1:8102", "p=127.0.0.1:8101,q=127.0.0.1:8101", "q=127.0.0.1:8101", "p=127.0.0.1:8101/"} {
		if _, err := nodeRoutes("p", v); err == nil {
			t.Errorf("accepted %s", v)
		}
	}
}

func TestPrivateNodeRouteTable(t *testing.T) {
	if _, err := parseNodeRoutes("p", "p=10.0.0.1:8101,q=[fd00::2]:8101", true); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"p=203.0.113.1:8101", "p=0.0.0.0:8101", "p=[fe80::1]:8101", "p=[::ffff:10.0.0.2]:8101", "p=10.0.0.2:443", "p=q.media.internal:8101"} {
		if _, err := parseNodeRoutes("p", route, true); err == nil {
			t.Fatalf("allowed %s", route)
		}
	}
}
