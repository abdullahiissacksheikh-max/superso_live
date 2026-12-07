package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extModel "superso.io/core/internal/modules/extauth/model"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	"superso.io/core/pkg/event"
)

type pumpUsers struct {
	authRepo.UserRepository
	known string
}

func (u pumpUsers) FindByPhone(_ context.Context, phone string, _ uuid.UUID) (*authModel.AuthUser, error) {
	if phone == u.known {
		return &authModel.AuthUser{PhoneVerified: true}, nil
	}
	return nil, authErrors.ErrUserNotFound
}

type pumpProviders struct {
	authRepo.ProviderRepository
	config authModel.ProviderConfigMap
}

func (p pumpProviders) FindByProvider(context.Context, uuid.UUID, authModel.ProviderType) (*authModel.AuthProviderConfig, error) {
	return &authModel.AuthProviderConfig{IsEnabled: true, Config: p.config}, nil
}

type pumpOTPs struct {
	extRepo.OTPRepository
	created []string
}

func (o *pumpOTPs) Create(_ context.Context, _ uuid.UUID, _ *uuid.UUID, target string, _ extModel.OTPChannel, _ extModel.OTPPurpose, _ authModel.OTPFormat, _ int, _ time.Duration, _, _ string) (*extModel.AuthOTP, string, error) {
	o.created = append(o.created, target)
	return &extModel.AuthOTP{}, "000000", nil
}

type pumpEvents struct {
	event.Engine
	sent chan string
}

func (e pumpEvents) DispatchOTP(_ context.Context, _ uuid.UUID, _ string, _ authModel.TemplateType, d event.TemplateData) error {
	e.sent <- d.Phone
	return errors.New("provider unavailable")
}

func TestClosedRegistrationDoesNotMessageOrRevealUnknownNumbers(t *testing.T) {
	const known, unknown = "+252615000001", "+252615999999"
	otps := &pumpOTPs{}
	events := pumpEvents{sent: make(chan string, 4)}
	s := &phoneService{
		userRepo:     pumpUsers{known: known},
		providerRepo: pumpProviders{config: authModel.ProviderConfigMap{"allow_registration": false}},
		otpRepo:      otps,
		eventEngine:  events,
	}
	for _, phone := range []string{unknown, known} {
		// Identical result even though delivery to the known number fails.
		if err := s.SendOTP(context.Background(), uuid.New(), phone, string(extModel.OTPPurposePhoneLogin), "", ""); err != nil {
			t.Fatalf("%s: %v", phone, err)
		}
	}
	if len(otps.created) != 2 {
		t.Fatalf("both numbers must pass the same admission accounting: %v", otps.created)
	}
	select {
	case phone := <-events.sent:
		if phone != known {
			t.Fatalf("messaged %s", phone)
		}
	case <-time.After(time.Second):
		t.Fatal("known number was not messaged")
	}
	select {
	case phone := <-events.sent:
		t.Fatalf("unexpected second message to %s", phone)
	case <-time.After(100 * time.Millisecond):
	}
}
