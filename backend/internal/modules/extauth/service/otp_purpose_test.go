package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	extErrors "superso.io/core/internal/modules/extauth/errors"
)

func TestUnsupportedOTPPurposesRejectedBeforeRepositoryOrDelivery(t *testing.T) {
	projectID := uuid.New()
	phone := &phoneService{}
	email := &emailService{}
	for _, purpose := range []string{"", "reset_password", "change_phone", "admin", "verify_email"} {
		if err := phone.SendOTP(context.Background(), projectID, "+252611111111", purpose, "", ""); !errors.Is(err, extErrors.ErrInvalidOTPPurpose) {
			t.Errorf("phone send purpose %q: %v", purpose, err)
		}
	}
	for _, purpose := range []string{"", "reset_password", "change_email", "admin", "phone_login"} {
		if err := email.SendOTP(context.Background(), projectID, "person@example.test", purpose, "", ""); !errors.Is(err, extErrors.ErrInvalidOTPPurpose) {
			t.Errorf("email send purpose %q: %v", purpose, err)
		}
	}
}
