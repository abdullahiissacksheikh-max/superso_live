package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"io"
	"strconv"
	"strings"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/admin/dto"
	"superso.io/core/internal/modules/admin/model"
	"superso.io/core/internal/modules/admin/repository"

	"superso.io/core/internal/modules/admin/validator"
	"superso.io/core/pkg/response"
	"superso.io/core/pkg/utils"
	"time"
)

type DeveloperHandler struct {
	db   *database.DB
	repo repository.AdminRepository
}

func NewDeveloperHandler(db *database.DB, secret string) *DeveloperHandler {
	repo := repository.NewAdminRepository(db)
	return &DeveloperHandler{db: db, repo: repo}
}
func strictBody(c *fiber.Ctx, v any) error {
	d := json.NewDecoder(bytes.NewReader(c.Body()))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return errors.New("invalid request fields")
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("invalid request body")
	}
	return nil
}
func (h *DeveloperHandler) failure(c *fiber.Ctx, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return response.Error(c, 404, "developer not found")
	}
	if strings.Contains(err.Error(), "duplicate key") {
		return response.Error(c, 409, "username or email already exists")
	}
	return response.Error(c, 500, "operation failed")
}
func (h *DeveloperHandler) transaction(c *fiber.Ctx, fn func(*sql.Tx) error) error {
	tx, e := h.db.BeginTx(c.UserContext(), nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}
func record(c *fiber.Ctx, tx *sql.Tx, target uuid.UUID, action string) error {
	_, e := tx.ExecContext(c.UserContext(), `INSERT INTO admin_access_audit(actor_id,target_id,action) VALUES($1,$2,$3)`, c.Locals("admin_id"), target, action)
	return e
}
func (h *DeveloperHandler) target(c *fiber.Ctx, tx *sql.Tx) (uuid.UUID, error) {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return uuid.Nil, sql.ErrNoRows
	}
	var role string
	e = tx.QueryRowContext(c.UserContext(), `SELECT role FROM admins WHERE id=$1 FOR UPDATE`, id).Scan(&role)
	if e != nil {
		return uuid.Nil, e
	}
	if role == "super_admin" {
		return uuid.Nil, errProtected
	}
	return id, nil
}

var errProtected = errors.New("super admin accounts cannot be modified through developer management")

func (h *DeveloperHandler) operationError(c *fiber.Ctx, e error) error {
	if errors.Is(e, errProtected) {
		return response.Error(c, 403, e.Error())
	}
	if errors.Is(e, errDeactivated) {
		return response.Error(c, 409, e.Error())
	}
	return h.failure(c, e)
}

var errDeactivated = errors.New("deactivated accounts cannot be re-enabled")

func (h *DeveloperHandler) Stats(c *fiber.Ctx) error {
	var total, enabled, disabled, recent int
	e := h.db.QueryRowContext(c.UserContext(), `SELECT count(*),count(*) FILTER(WHERE status='active' AND deactivated_at IS NULL),count(*) FILTER(WHERE status<>'active' OR deactivated_at IS NOT NULL),count(*) FILTER(WHERE created_at>=NOW()-INTERVAL '30 days') FROM admins WHERE role<>'super_admin'`).Scan(&total, &enabled, &disabled, &recent)
	if e != nil {
		return h.failure(c, e)
	}
	return response.Success(c, 200, "developer statistics", fiber.Map{"total": total, "enabled": enabled, "disabled": disabled, "recently_created": recent})
}
func (h *DeveloperHandler) List(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	size, _ := strconv.Atoi(c.Query("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if page > 100000 {
		page = 100000
	}
	if size < 1 || size > 100 {
		size = 20
	}
	q := strings.TrimSpace(c.Query("q"))
	if len(q) > 255 {
		return response.Error(c, 422, "search too long")
	}
	status := c.Query("status")
	where := `role<>'super_admin' AND ($1='' OR full_name ILIKE '%'||$1||'%' OR email ILIKE '%'||$1||'%' OR username ILIKE '%'||$1||'%') AND ($2='' OR ($2='deactivated' AND deactivated_at IS NOT NULL) OR (status::text=$2 AND deactivated_at IS NULL))`
	var total int
	if e := h.db.QueryRowContext(c.UserContext(), `SELECT count(*) FROM admins WHERE `+where, q, status).Scan(&total); e != nil {
		return h.failure(c, e)
	}
	rows, e := h.db.QueryContext(c.UserContext(), `SELECT id FROM admins WHERE `+where+` ORDER BY created_at DESC,id LIMIT $3 OFFSET $4`, q, status, size, (page-1)*size)
	if e != nil {
		return h.failure(c, e)
	}
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return h.failure(c, e)
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return h.failure(c, e)
	}
	out := []dto.AdminResponse{}
	for _, id := range ids {
		a, e := h.repo.FindByID(c.UserContext(), id)
		if e != nil {
			return h.failure(c, e)
		}
		out = append(out, dto.ToAdminResponse(a))
	}
	return response.Success(c, 200, "developers", fiber.Map{"developers": out, "total": total, "page": page, "page_size": size})
}
func (h *DeveloperHandler) Detail(c *fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return h.failure(c, sql.ErrNoRows)
	}
	a, e := h.repo.FindByID(c.UserContext(), id)
	if e != nil {
		return h.failure(c, sql.ErrNoRows)
	}
	if a.Role == model.RoleSuperAdmin {
		return response.Error(c, 403, errProtected.Error())
	}
	return response.Success(c, 200, "developer", dto.ToAdminResponse(a))
}
func (h *DeveloperHandler) Create(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if strictBody(c, &req) != nil {
		return response.Error(c, 400, "invalid request fields")
	}
	if errs := validator.ValidateRegister(&req); len(errs) > 0 {
		return c.Status(422).JSON(fiber.Map{"success": false, "errors": errs})
	}
	hash, e := utils.HashPassword(req.Password)
	if e != nil {
		return h.failure(c, e)
	}
	id := uuid.New()
	e = h.transaction(c, func(tx *sql.Tx) error {
		_, e := tx.ExecContext(c.UserContext(), `INSERT INTO admins(id,full_name,username,email,phone,password_hash,role) VALUES($1,$2,$3,$4,$5,$6,'developer')`, id, strings.TrimSpace(req.FullName), strings.TrimSpace(req.Username), strings.ToLower(strings.TrimSpace(req.Email)), strings.TrimSpace(req.Phone), hash)
		if e != nil {
			return e
		}
		return record(c, tx, id, "developer_created")
	})
	if e != nil {
		return h.operationError(c, e)
	}
	a, e := h.repo.FindByID(c.UserContext(), id)
	if e != nil {
		return h.failure(c, e)
	}
	return response.Success(c, 201, "developer created", dto.ToAdminResponse(a))
}

type editDeveloper struct {
	FullName string `json:"full_name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

func (h *DeveloperHandler) Edit(c *fiber.Ctx) error {
	var r editDeveloper
	if strictBody(c, &r) != nil {
		return response.Error(c, 400, "invalid request fields")
	}
	v := dto.RegisterRequest{FullName: r.FullName, Username: r.Username, Email: r.Email, Phone: r.Phone, Password: "validation-only", ConfirmPassword: "validation-only"}
	if errs := validator.ValidateRegister(&v); len(errs) > 0 {
		return c.Status(422).JSON(fiber.Map{"success": false, "errors": errs})
	}
	e := h.transaction(c, func(tx *sql.Tx) error {
		id, e := h.target(c, tx)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(c.UserContext(), `UPDATE admins SET full_name=$1,username=$2,email=$3,phone=$4,updated_at=NOW() WHERE id=$5`, strings.TrimSpace(r.FullName), strings.TrimSpace(r.Username), strings.ToLower(strings.TrimSpace(r.Email)), strings.TrimSpace(r.Phone), id)
		if e != nil {
			return e
		}
		return record(c, tx, id, "profile_updated")
	})
	if e != nil {
		return h.operationError(c, e)
	}
	return h.Detail(c)
}
func (h *DeveloperHandler) Status(c *fiber.Ctx) error {
	var r struct {
		Enabled *bool `json:"enabled"`
	}
	if strictBody(c, &r) != nil || r.Enabled == nil {
		return response.Error(c, 422, "enabled boolean required")
	}
	e := h.transaction(c, func(tx *sql.Tx) error {
		id, e := h.target(c, tx)
		if e != nil {
			return e
		}
		var dead bool
		e = tx.QueryRowContext(c.UserContext(), `SELECT deactivated_at IS NOT NULL FROM admins WHERE id=$1`, id).Scan(&dead)
		if e != nil {
			return e
		}
		if dead {
			return errDeactivated
		}
		status, action := "inactive", "developer_disabled"
		if *r.Enabled {
			status, action = "active", "developer_enabled"
		}
		_, e = tx.ExecContext(c.UserContext(), `UPDATE admins SET status=$1,session_version=session_version+1,updated_at=NOW() WHERE id=$2`, status, id)
		if e != nil {
			return e
		}
		return record(c, tx, id, action)
	})
	if e != nil {
		return h.operationError(c, e)
	}
	return h.Detail(c)
}
func (h *DeveloperHandler) Deactivate(c *fiber.Ctx) error {
	e := h.transaction(c, func(tx *sql.Tx) error {
		id, e := h.target(c, tx)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(c.UserContext(), `UPDATE admins SET status='inactive',deactivated_at=COALESCE(deactivated_at,NOW()),session_version=session_version+1,updated_at=NOW() WHERE id=$1`, id)
		if e != nil {
			return e
		}
		return record(c, tx, id, "developer_deactivated")
	})
	if e != nil {
		return h.operationError(c, e)
	}
	return response.Success(c, 200, "developer deactivated; projects and ownership preserved", nil)
}
func (h *DeveloperHandler) ResetPassword(c *fiber.Ctx) error {
	var r struct {
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if strictBody(c, &r) != nil {
		return response.Error(c, 400, "invalid request fields")
	}
	if len(r.Password) < 8 || len(r.Password) > 72 || r.Password != r.ConfirmPassword {
		return response.Error(c, 422, "passwords must match and contain 8 to 72 bytes")
	}
	hash, e := utils.HashPassword(r.Password)
	if e != nil {
		return h.failure(c, e)
	}
	e = h.transaction(c, func(tx *sql.Tx) error {
		id, e := h.target(c, tx)
		if e != nil {
			return e
		}
		if e = record(c, tx, id, "password_reset_initiated"); e != nil {
			return e
		}
		_, e = tx.ExecContext(c.UserContext(), `UPDATE admins SET password_hash=$1,must_change_password=true,session_version=session_version+1,updated_at=NOW() WHERE id=$2`, hash, id)
		if e != nil {
			return e
		}
		return record(c, tx, id, "password_reset_completed")
	})
	if e != nil {
		return h.operationError(c, e)
	}
	return response.Success(c, 200, "password reset; developer must change password on next sign in", nil)
}
func (h *DeveloperHandler) Audit(c *fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return h.failure(c, sql.ErrNoRows)
	}
	rows, e := h.db.QueryContext(c.UserContext(), `SELECT id,actor_id,target_id,action,created_at FROM admin_access_audit WHERE target_id=$1 ORDER BY created_at DESC,id DESC LIMIT 100`, id)
	if e != nil {
		return h.failure(c, e)
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id, actor, target uuid.UUID
		var action string
		var at time.Time
		if e = rows.Scan(&id, &actor, &target, &action, &at); e != nil {
			return h.failure(c, e)
		}
		out = append(out, fiber.Map{"id": id, "actor_id": actor, "target_id": target, "action": action, "created_at": at})
	}
	if e = rows.Err(); e != nil {
		return h.failure(c, e)
	}
	return response.Success(c, 200, "audit events", out)
}
