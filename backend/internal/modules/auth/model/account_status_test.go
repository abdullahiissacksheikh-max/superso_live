package model

import "testing"

// PLAT-03: account status follows the identity the account signs in with.
func TestAccountStatusFollowsSignInIdentity(t *testing.T) {
	cases := []struct {
		name string
		u    AuthUser
		want string
	}{
		{"phone account with verified phone", AuthUser{Provider: "phone", PhoneVerified: true}, "active"},
		{"phone account, phone not verified", AuthUser{Provider: "phone"}, "unverified"},
		{"phone account: an email flag does not verify the phone", AuthUser{Provider: "phone", Verified: true}, "unverified"},
		{"email account with verified email", AuthUser{Provider: "email", Verified: true}, "active"},
		{"email account: a verified phone does not verify the email", AuthUser{Provider: "email", PhoneVerified: true}, "unverified"},
		{"google account with provider-verified email", AuthUser{Provider: "google", Verified: true}, "active"},
		{"facebook account signed in without a verified email", AuthUser{Provider: "facebook", ProviderUID: strPtr("fb-123")}, "active"},
		{"facebook account without provider identity or email", AuthUser{Provider: "facebook"}, "unverified"},
		{"disabled verified phone account stays disabled", AuthUser{Provider: "phone", PhoneVerified: true, Disabled: true}, "disabled"},
		{"disabled unverified account stays disabled", AuthUser{Provider: "email", Disabled: true}, "disabled"},
	}
	for _, c := range cases {
		if got := c.u.AccountStatus(); got != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}

func strPtr(s string) *string { return &s }
