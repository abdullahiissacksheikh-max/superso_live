package service

import (
	"github.com/google/uuid"
	"strings"
	"testing"
)

func TestATControlConfiguration(t *testing.T) {
	t.Setenv("MEDIA_AT_SANDBOX_CONTROL_PORT", "")
	t.Setenv("MEDIA_AT_SANDBOX_CONTROL_HMAC", "")
	if ctrl, err := loadATControl(); err != nil || ctrl != nil {
		t.Fatal("must default off")
	}
	project := uuid.NewString()
	key := strings.Repeat("ab", 32)
	for _, bad := range [][3]string{
		{"8080", "", project}, {"", key, project}, {"443", key, project}, {"8080/path", key, project}, {"8080", strings.Repeat("00", 32), project}, {"8080", key, ""}, {"8080", key, project + "," + project},
	} {
		t.Setenv("MEDIA_AT_SANDBOX_CONTROL_PORT", bad[0])
		t.Setenv("MEDIA_AT_SANDBOX_CONTROL_HMAC", bad[1])
		t.Setenv("MEDIA_SIP_CARRIER_PROJECTS", bad[2])
		if ctrl, err := loadATControl(); err == nil || ctrl != nil {
			t.Fatal("unsafe control config")
		}
	}
}
