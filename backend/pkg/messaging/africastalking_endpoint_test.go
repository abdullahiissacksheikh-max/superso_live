package messaging

import "testing"

func TestAfricasTalkingSandboxEndpoint(t *testing.T) {
	if AfricasTalkingEndpoint("sandbox") != AfricasTalkingSandboxURL || AfricasTalkingEndpoint("acme") == AfricasTalkingSandboxURL {
		t.Fatal("sandbox routing wrong")
	}
}
