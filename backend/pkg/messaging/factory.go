package messaging

import (
	"fmt"

	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/pkg/crypto"
)

// NewSMSProvider constructs the correct SMSProvider adapter from a persisted integration.
// credentials is the raw IntegrationCredentials map from the database (may contain _enc fields).
// encKey is the AES encryption key used to decrypt secrets.
//
// Adding a new SMS provider: create an adapter file and add a case here. Nothing else changes.
func NewSMSProvider(provider model.IntegrationProvider, credentials model.IntegrationCredentials, encKey []byte) (SMSProvider, error) {
	switch provider {
	case model.IntegrationProviderAfricasTalking:
		apiKeyEnc, _ := credentials["api_key_enc"].(string)
		apiKey, err := crypto.Decrypt(encKey, apiKeyEnc)
		if err != nil {
			return nil, fmt.Errorf("messaging.NewSMSProvider: decrypt africastalking api_key: %w", err)
		}
		username, _ := credentials["username"].(string)
		senderID, _ := credentials["sender_id"].(string)
		return NewAfricasTalkingAdapter(apiKey, username, senderID), nil

	case model.IntegrationProviderHormuud:
		passEnc, _ := credentials["password_enc"].(string)
		password, err := crypto.Decrypt(encKey, passEnc)
		if err != nil {
			return nil, fmt.Errorf("messaging.NewSMSProvider: decrypt hormuud password: %w", err)
		}
		username, _ := credentials["username"].(string)
		senderID, _ := credentials["sender_id"].(string)
		authTypeStr, _ := credentials["auth_type"].(string)
		validity := 3600
		if v, ok := credentials["validity"].(float64); ok {
			validity = int(v)
		}
		authType := HormuudAuthType(authTypeStr)
		return NewHormuudAdapter(username, password, senderID, validity, authType), nil

	default:
		return nil, fmt.Errorf("messaging.NewSMSProvider: unsupported provider %q", provider)
	}
}

// NewEmailProvider constructs the correct EmailProvider adapter from a persisted integration.
func NewEmailProvider(provider model.IntegrationProvider, credentials model.IntegrationCredentials, encKey []byte) (EmailProvider, error) {
	switch provider {
	case model.IntegrationProviderResend:
		apiKeyEnc, _ := credentials["api_key_enc"].(string)
		apiKey, err := crypto.Decrypt(encKey, apiKeyEnc)
		if err != nil {
			return nil, fmt.Errorf("messaging.NewEmailProvider: decrypt resend api_key: %w", err)
		}
		fromEmail, _ := credentials["from_email"].(string)
		replyTo, _ := credentials["reply_to"].(string)
		return NewResendAdapter(apiKey, fromEmail, replyTo), nil

	default:
		return nil, fmt.Errorf("messaging.NewEmailProvider: unsupported provider %q", provider)
	}
}
