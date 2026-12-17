package tests

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	payrepo "superso.io/core/internal/modules/payment/repository"
	payroutes "superso.io/core/internal/modules/payment/routes"
	paysvc "superso.io/core/internal/modules/payment/service"
	projects "superso.io/core/internal/modules/project/repository"
)

func TestProjectDGatewayFormCore(t *testing.T) {
	dir := os.Getenv("PROJECT_D_FIXTURE")
	if dir == "" {
		t.Skip("requires isolated gateway form runner")
	}
	base := getEnv(t)
	owner := newTenant(t, base)
	ctx := t.Context()
	store := payrepo.New(base.db)
	service := paysvc.New(store, testSecret)
	_, err := service.SaveGateway(ctx, owner.ProjectID, paymentdto.SaveGatewayRequest{MerchantUID: "fixture-original", APIUserID: "fixture-user", APIURL: "https://sandbox.waafipay.com/asm", APIKey: "original-test-input", Environment: "sandbox"})
	if err != nil {
		t.Fatal("synthetic setup failed")
	}
	readRow := func() (string, string, [32]byte) {
		t.Helper()
		g, e := store.GetGatewayByProject(ctx, owner.ProjectID, "waafipay")
		if e != nil || g == nil || !g.HasAPICredentials() || g.HasHPPCredentials() || g.StoreID != "" || g.HPPKeyEncrypted != "" || g.APIKeyEncrypted == "fixture-only-replacement" {
			t.Fatal("invalid Direct-only persistence")
		}
		return g.MerchantUID, g.Status, sha256.Sum256([]byte(g.APIKeyEncrypted))
	}
	_, _, originalHash := readRow()
	app := fiber.New()
	api := app.Group("/api/v1")
	pr := projects.NewProjectRepository(base.db)
	api.Use("/projects/:projectId", middleware.JWTProtected(testSecret), middleware.ProjectOwner(func(ctx context.Context, pid, developer uuid.UUID) error {
		_, e := pr.FindByID(ctx, pid, developer)
		return e
	}))
	payroutes.RegisterPaymentAdminRoutes(api, service, testSecret)
	duration, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(duration, "/opt/homebrew/bin/node", "--require", filepath.Join(dir, "dom.cjs"), filepath.Join(dir, "form.cjs"))
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=" + filepath.Join(dir, "tmp"), "NODE_ENV=test"}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal("output pipe")
	}
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal("input pipe")
	}
	defer input.Close()
	if err = cmd.Start(); err != nil {
		t.Fatal("child startup")
	}
	done := false
	defer func() {
		if !done {
			cancel()
			input.Close()
			_ = cmd.Wait()
		}
	}()
	enc := json.NewEncoder(input)
	if enc.Encode(map[string]string{"project": owner.ProjectID.String()}) != nil {
		t.Fatal("init frame")
	}
	path := "/projects/" + owner.ProjectID.String() + "/payment/gateway"
	expected := []struct {
		method, path string
		status       int
	}{{"GET", path, 200}, {"POST", path, 400}, {"POST", path, 200}, {"PATCH", path + "/status", 200}, {"PATCH", path + "/status", 200}}
	lines := bufio.NewScanner(output)
	lines.Buffer(make([]byte, 8192), 8192)
	var updatedHash [32]byte
	for i, want := range expected {
		if !lines.Scan() {
			t.Fatalf("missing frame %d", i)
		}
		var frame struct {
			Method, Path string
			Body         json.RawMessage
		}
		if json.Unmarshal(lines.Bytes(), &frame) != nil || frame.Method != want.method || frame.Path != want.path {
			t.Fatalf("unexpected request %d", i)
		}
		req := httptest.NewRequest(want.method, "/api/v1"+want.path, bytes.NewReader(frame.Body))
		req.Header.Set("Authorization", "Bearer "+owner.AdminJWT)
		req.Header.Set("Content-Type", "application/json")
		resp, e := app.Test(req, 3000)
		if e != nil {
			t.Fatal("fiber request failed")
		}
		data, e := io.ReadAll(io.LimitReader(resp.Body, 8192))
		resp.Body.Close()
		if e != nil || resp.StatusCode != want.status || len(data) >= 8192 || bytes.Contains(data, []byte("fixture-only-replacement")) || bytes.Contains(data, []byte("original-test-input")) || bytes.Contains(data, []byte("key_encrypted")) {
			t.Fatalf("unexpected or unredacted response %d, HTTP %d", i, resp.StatusCode)
		}
		merchant, status, cipherHash := readRow()
		switch i {
		case 0, 1:
			if merchant != "fixture-original" || cipherHash != originalHash || status != "active" {
				t.Fatal("rejected edit mutated previous configuration")
			}
		case 2:
			if merchant != "fixture-updated" || cipherHash == originalHash || status != "active" {
				t.Fatal("corrected replacement not persisted")
			}
			updatedHash = cipherHash
		case 3, 4:
			mode := "inactive"
			if i == 4 {
				mode = "active"
			}
			if merchant != "fixture-updated" || cipherHash != updatedHash || status != mode {
				t.Fatal("status change lost gateway settings")
			}
		}
		if enc.Encode(map[string]interface{}{"status": resp.StatusCode, "data": json.RawMessage(data)}) != nil {
			t.Fatal("response frame")
		}
	}
	if !lines.Scan() || string(lines.Bytes()) != `{"done":true}` {
		t.Fatal("incomplete form checks")
	}
	input.Close()
	if cmd.Wait() != nil {
		done = true
		t.Fatal("form child failed")
	}
	done = true
	var count int
	if err := base.db.QueryRow("SELECT count(*) FROM payment_transactions WHERE project_id=$1", owner.ProjectID).Scan(&count); err != nil || count != 0 {
		t.Fatal("expected zero payment transactions")
	}
}
