package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/credit"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/pkg/response"
)

func smsError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, credit.ErrInvalid):
		return response.CodedError(c, fiber.StatusBadRequest, credit.ErrInvalid.Error(), strings.TrimPrefix(err.Error(), credit.ErrInvalid.Error()+": "))
	case errors.Is(err, credit.ErrAccountNotFound):
		return response.CodedError(c, fiber.StatusNotFound, credit.ErrAccountNotFound.Error(), "credit account not found")
	case errors.Is(err, credit.ErrAccountExists):
		return response.CodedError(c, fiber.StatusConflict, credit.ErrAccountExists.Error(), "this project already has an account with that reference")
	case errors.Is(err, credit.ErrDuplicatePackage):
		return response.CodedError(c, fiber.StatusConflict, credit.ErrDuplicatePackage.Error(), "a package with that source note is already recorded")
	case errors.Is(err, authErrors.ErrProjectNotFound), errors.Is(err, authErrors.ErrNotProjectOwner):
		return mapAuthError(c, err)
	}
	slog.Error("auth sms management failed", "error", err)
	return mapAuthError(c, err)
}

// strictBody rejects unknown fields: these writes replace whole objects, so a
// misspelled cap must not silently remove a limit.
func strictBody(c *fiber.Ctx, out any) error {
	d := json.NewDecoder(bytes.NewReader(c.Body()))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return errors.Join(credit.ErrInvalid, err)
	}
	return nil
}

func smsIdentity(c *fiber.Ctx) (projectID, developerID uuid.UUID, ok bool, err error) {
	developerID = mustDeveloperID(c)
	if developerID == uuid.Nil {
		return projectID, developerID, false, response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, parseErr := uuid.Parse(c.Params("projectId"))
	if parseErr != nil {
		return projectID, developerID, false, response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	return projectID, developerID, true, nil
}

// GetMetrics handles GET /api/v1/projects/:projectId/auth/usage/metrics.
func (h *UsageHandler) GetMetrics(c *fiber.Ctx) error {
	projectID, developerID, ok, err := smsIdentity(c)
	if !ok {
		return err
	}
	out, err := h.svc.GetMetrics(c.UserContext(), projectID, developerID, c.Query("period"))
	if err != nil {
		return smsError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "usage metrics retrieved", out)
}

// sms runs an owner-checked manager operation.
func (h *UsageHandler) sms(c *fiber.Ctx, status int, message string, run func(m *credit.Manager, projectID, developerID uuid.UUID) (any, error)) error {
	projectID, developerID, ok, err := smsIdentity(c)
	if !ok {
		return err
	}
	manager, err := h.svc.SMSAdmin(c.UserContext(), projectID, developerID)
	if err != nil {
		return smsError(c, err)
	}
	out, err := run(manager, projectID, developerID)
	if err != nil {
		return smsError(c, err)
	}
	return response.Success(c, status, message, out)
}

// accountWrite parses :accountId and a strict body before applying a change.
func accountWrite[T any](h *UsageHandler, c *fiber.Ctx, status int, message string, apply func(*credit.Manager, uuid.UUID, uuid.UUID, uuid.UUID, T) (*credit.AccountDetail, error)) error {
	return h.sms(c, status, message, func(m *credit.Manager, p, d uuid.UUID) (any, error) {
		id, err := uuid.Parse(c.Params("accountId"))
		if err != nil {
			return nil, credit.ErrAccountNotFound
		}
		var in T
		if err := strictBody(c, &in); err != nil {
			return nil, err
		}
		return apply(m, p, d, id, in)
	})
}

func (h *UsageHandler) GetSMSLimits(c *fiber.Ctx) error {
	return h.sms(c, fiber.StatusOK, "sms limits retrieved", func(m *credit.Manager, p, _ uuid.UUID) (any, error) {
		return m.GetLimits(c.UserContext(), p)
	})
}

func (h *UsageHandler) PutSMSLimits(c *fiber.Ctx) error {
	return h.sms(c, fiber.StatusOK, "sms limits saved", func(m *credit.Manager, p, d uuid.UUID) (any, error) {
		var in credit.Limits
		if err := strictBody(c, &in); err != nil {
			return nil, err
		}
		return m.PutLimits(c.UserContext(), p, d, in)
	})
}

func (h *UsageHandler) ListCreditAccounts(c *fiber.Ctx) error {
	return h.sms(c, fiber.StatusOK, "credit accounts retrieved", func(m *credit.Manager, p, _ uuid.UUID) (any, error) {
		accounts, err := m.ListAccounts(c.UserContext(), p)
		if err != nil {
			return nil, err
		}
		ready, err := m.ProjectReadiness(c.UserContext(), p)
		if err != nil {
			return nil, err
		}
		return fiber.Map{"accounts": accounts, "send_ready": ready.SendReady, "blocked_reason": ready.BlockedReason}, nil
	})
}

func (h *UsageHandler) GetCreditAccount(c *fiber.Ctx) error {
	return h.sms(c, fiber.StatusOK, "credit account retrieved", func(m *credit.Manager, p, _ uuid.UUID) (any, error) {
		id, err := uuid.Parse(c.Params("accountId"))
		if err != nil {
			return nil, credit.ErrAccountNotFound
		}
		return m.GetAccount(c.UserContext(), p, id)
	})
}

func (h *UsageHandler) CreateCreditAccount(c *fiber.Ctx) error {
	return h.sms(c, fiber.StatusCreated, "credit account created", func(m *credit.Manager, p, d uuid.UUID) (any, error) {
		var in credit.NewAccount
		if err := strictBody(c, &in); err != nil {
			return nil, err
		}
		return m.CreateAccount(c.UserContext(), p, d, in)
	})
}

func (h *UsageHandler) UpdateCreditAccount(c *fiber.Ctx) error {
	return accountWrite(h, c, fiber.StatusOK, "credit account saved", func(m *credit.Manager, p, d, id uuid.UUID, in credit.AccountSettings) (*credit.AccountDetail, error) {
		return m.UpdateAccount(c.UserContext(), p, d, id, in)
	})
}

func (h *UsageHandler) AddCreditPackage(c *fiber.Ctx) error {
	return accountWrite(h, c, fiber.StatusCreated, "credit package recorded", func(m *credit.Manager, p, d, id uuid.UUID, in credit.Package) (*credit.AccountDetail, error) {
		if in.ID != uuid.Nil {
			return nil, credit.ErrInvalid
		}
		return m.AddPackage(c.UserContext(), p, d, id, in)
	})
}

func (h *UsageHandler) PutCreditTariff(c *fiber.Ctx) error {
	return accountWrite(h, c, fiber.StatusOK, "credit tariff saved", func(m *credit.Manager, p, d, id uuid.UUID, in credit.Tariff) (*credit.AccountDetail, error) {
		return m.PutTariff(c.UserContext(), p, d, id, in)
	})
}

func (h *UsageHandler) ReconcileCredit(c *fiber.Ctx) error {
	return accountWrite(h, c, fiber.StatusCreated, "balance reconciliation recorded", func(m *credit.Manager, p, d, id uuid.UUID, in credit.Reconciliation) (*credit.AccountDetail, error) {
		return m.Reconcile(c.UserContext(), p, d, id, in)
	})
}
