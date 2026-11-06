package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	"superso.io/core/pkg/messaging"
)

// MessageLogService orchestrates outgoing message delivery and logging.
type MessageLogService interface {
	// SendSMS selects the active SMS integration for projectID, sends the message,
	// and persists a MessageLog entry with the final delivery status.
	SendSMS(ctx context.Context, projectID uuid.UUID, integrationID uuid.UUID, msg messaging.SMSMessage, templateType *string) (*model.MessageLog, error)
	// SendEmail selects the active email integration for projectID, sends the email,
	// and persists a MessageLog entry with the final delivery status.
	SendEmail(ctx context.Context, projectID uuid.UUID, integrationID uuid.UUID, msg messaging.EmailMessage, templateType *string) (*model.MessageLog, error)
	// ListLogs returns paginated message logs for a project.
	ListLogs(ctx context.Context, projectID, developerID uuid.UUID, limit, offset int) ([]*model.MessageLog, error)
}

type messageLogService struct {
	logRepo       authRepo.MessageLogRepository
	integRepo     authRepo.IntegrationRepository
	projectRepo   projectOwnershipChecker
	encKey        []byte
}

// NewMessageLogService constructs a MessageLogService.
func NewMessageLogService(
	logRepo authRepo.MessageLogRepository,
	integRepo authRepo.IntegrationRepository,
	projChecker projectOwnershipChecker,
	encKey []byte,
) MessageLogService {
	return &messageLogService{
		logRepo:     logRepo,
		integRepo:   integRepo,
		projectRepo: projChecker,
		encKey:      encKey,
	}
}

func (s *messageLogService) SendSMS(
	ctx context.Context,
	projectID uuid.UUID,
	integrationID uuid.UUID,
	msg messaging.SMSMessage,
	templateType *string,
) (*model.MessageLog, error) {
	integ, err := s.integRepo.FindByID(ctx, integrationID)
	if err != nil {
		slog.Error("messaging: integration lookup failed", "project", projectID, "integration", integrationID, "error", err)
		return nil, fmt.Errorf("messageLogService.SendSMS: find integration: %w", err)
	}
	slog.Info("messaging: integration found", "project", projectID, "provider", integ.Provider, "channel", "sms")

	provider, err := messaging.NewSMSProvider(integ.Provider, integ.Credentials, s.encKey)
	if err != nil {
		slog.Error("messaging: provider initialization failed", "project", projectID, "provider", integ.Provider, "error", err)
		return nil, fmt.Errorf("messageLogService.SendSMS: build provider: %w", err)
	}
	slog.Info("messaging: provider initialized", "project", projectID, "provider", integ.Provider)

	// Create pending log before sending so we have an ID even if send panics.
	iid := integrationID
	log := &model.MessageLog{
		ProjectID:     projectID,
		IntegrationID: &iid,
		Provider:      string(integ.Provider),
		MessageType:   model.MessageTypeSMS,
		TemplateType:  templateType,
		Recipient:     msg.To,
		Message:       msg.Body,
		Status:        model.MessageStatusPending,
	}
	if msg.UserID != "" {
		uid, err := uuid.Parse(msg.UserID)
		if err == nil {
			log.UserID = &uid
		}
	}

	saved, err := s.logRepo.Create(ctx, log)
	if err != nil {
		return nil, fmt.Errorf("messageLogService.SendSMS: create log: %w", err)
	}
	slog.Info("messaging: SMS queued", "project", projectID, "log_id", saved.ID, "provider", integ.Provider)

	result, sendErr := provider.Send(ctx, msg)

	status := model.MessageStatus(result.Status)
	var provMsgID *string
	var errMsg *string
	if result.MessageID != "" {
		provMsgID = &result.MessageID
	}
	if result.Error != "" {
		errMsg = &result.Error
	}

	_ = s.logRepo.UpdateStatus(ctx, saved.ID, status, provMsgID, errMsg)
	saved.Status = status
	saved.ProviderMessageID = provMsgID
	saved.Error = errMsg

	// A provider can fail two ways: a hard Go error (network, auth, malformed
	// request) or a soft failure reported only through result.Status/Error
	// (e.g. the gateway accepted the HTTP call but rejected the message).
	// Previously both were swallowed here (`_ = err`, and no status check),
	// so SendSMS always returned (saved, nil) — success — even when nothing
	// was actually delivered. Callers (event.Engine.DispatchOTP and friends)
	// relied on this return value to decide whether to report failure, so
	// every real provider failure was invisible end-to-end.
	if sendErr != nil {
		slog.Error("messaging: SMS send failed", "project", projectID, "provider", integ.Provider, "log_id", saved.ID, "error", sendErr)
		return saved, fmt.Errorf("messageLogService.SendSMS: %w: %v", authErrors.ErrMessagingSendFailed, sendErr)
	}
	if status == model.MessageStatusFailed {
		failMsg := "unknown provider error"
		if errMsg != nil {
			failMsg = *errMsg
		}
		slog.Error("messaging: SMS send failed", "project", projectID, "provider", integ.Provider, "log_id", saved.ID, "error", failMsg)
		return saved, fmt.Errorf("messageLogService.SendSMS: %w: %s", authErrors.ErrMessagingSendFailed, failMsg)
	}
	slog.Info("messaging: SMS sent", "project", projectID, "provider", integ.Provider, "log_id", saved.ID)
	return saved, nil
}

func (s *messageLogService) SendEmail(
	ctx context.Context,
	projectID uuid.UUID,
	integrationID uuid.UUID,
	msg messaging.EmailMessage,
	templateType *string,
) (*model.MessageLog, error) {
	integ, err := s.integRepo.FindByID(ctx, integrationID)
	if err != nil {
		slog.Error("messaging: integration lookup failed", "project", projectID, "integration", integrationID, "error", err)
		return nil, fmt.Errorf("messageLogService.SendEmail: find integration: %w", err)
	}
	slog.Info("messaging: integration found", "project", projectID, "provider", integ.Provider, "channel", "email")

	provider, err := messaging.NewEmailProvider(integ.Provider, integ.Credentials, s.encKey)
	if err != nil {
		slog.Error("messaging: provider initialization failed", "project", projectID, "provider", integ.Provider, "error", err)
		return nil, fmt.Errorf("messageLogService.SendEmail: build provider: %w", err)
	}
	slog.Info("messaging: provider initialized", "project", projectID, "provider", integ.Provider)

	iid := integrationID
	log := &model.MessageLog{
		ProjectID:     projectID,
		IntegrationID: &iid,
		Provider:      string(integ.Provider),
		MessageType:   model.MessageTypeEmail,
		TemplateType:  templateType,
		Recipient:     msg.To,
		Message:       msg.HTML,
		Status:        model.MessageStatusPending,
	}
	if msg.UserID != "" {
		uid, err := uuid.Parse(msg.UserID)
		if err == nil {
			log.UserID = &uid
		}
	}

	saved, err := s.logRepo.Create(ctx, log)
	if err != nil {
		return nil, fmt.Errorf("messageLogService.SendEmail: create log: %w", err)
	}
	slog.Info("messaging: email queued", "project", projectID, "log_id", saved.ID, "provider", integ.Provider)

	result, sendErr := provider.Send(ctx, msg)

	status := model.MessageStatus(result.Status)
	var provMsgID *string
	var errMsg *string
	if result.MessageID != "" {
		provMsgID = &result.MessageID
	}
	if result.Error != "" {
		errMsg = &result.Error
	}

	_ = s.logRepo.UpdateStatus(ctx, saved.ID, status, provMsgID, errMsg)
	saved.Status = status
	saved.ProviderMessageID = provMsgID
	saved.Error = errMsg

	// See SendSMS for why both failure channels (Go error and result.Status)
	// must be checked — previously neither was, so this always returned a
	// nil error regardless of whether Resend actually delivered anything.
	if sendErr != nil {
		slog.Error("messaging: email send failed", "project", projectID, "provider", integ.Provider, "log_id", saved.ID, "error", sendErr)
		return saved, fmt.Errorf("messageLogService.SendEmail: %w: %v", authErrors.ErrMessagingSendFailed, sendErr)
	}
	if status == model.MessageStatusFailed {
		failMsg := "unknown provider error"
		if errMsg != nil {
			failMsg = *errMsg
		}
		slog.Error("messaging: email send failed", "project", projectID, "provider", integ.Provider, "log_id", saved.ID, "error", failMsg)
		return saved, fmt.Errorf("messageLogService.SendEmail: %w: %s", authErrors.ErrMessagingSendFailed, failMsg)
	}
	slog.Info("messaging: email sent", "project", projectID, "provider", integ.Provider, "log_id", saved.ID)
	return saved, nil
}

func (s *messageLogService) ListLogs(ctx context.Context, projectID, developerID uuid.UUID, limit, offset int) ([]*model.MessageLog, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	return s.logRepo.FindByProject(ctx, projectID, limit, offset)
}
