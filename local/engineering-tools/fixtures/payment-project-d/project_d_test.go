package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	paymentdto "superso.io/core/internal/modules/payment/dto"
)

// This external-consumer fixture is overlaid into the established ARCH07
// localhost-only test suite by its private runner.
func TestProjectDExternalDirectPurchase(t *testing.T) {
	dir := os.Getenv("PROJECT_D_FIXTURE")
	if dir == "" {
		t.Skip("requires the disposable Project D runner")
	}
	p := getPayEnv(t)
	for _, lang := range []string{"node", "dart"} {
		t.Run(lang, func(t *testing.T) {
			auth := getEnv(t)
			project := newTenant(t, auth)
			buyer := newUser(t, auth, project)
			session := login(t, auth, project, buyer).Access
			merchant := "M" + project.ProjectID.String()[:8]
			_, err := p.pay.SaveGateway(t.Context(), project.ProjectID, paymentdto.SaveGatewayRequest{
				MerchantUID: merchant, APIUserID: "fixture", APIKey: "synthetic-only",
				APIURL: p.fake.srv.URL, Environment: "sandbox", Currency: "USD",
			})
			if err != nil {
				t.Fatal("direct-only fixture gateway setup failed")
			}
			if err := p.pay.UpdateGatewayStatus(t.Context(), project.ProjectID, paymentdto.UpdateGatewayStatusRequest{Status: "active"}); err != nil {
				t.Fatal("gateway activation failed")
			}
			mustExec(t, auth, `INSERT INTO db_collections(project_id,path,name) VALUES($1,'orders','orders')`, project.ProjectID)
			mustExec(t, auth, `INSERT INTO db_rules(project_id,collection,rules,version,live_rules,live_revision,is_deployed) VALUES($1,'orders',$2::jsonb,1,$2::jsonb,1,true)`, project.ProjectID, `{"read":"auth","write":false}`)
			for _, outcome := range []string{"approved", "unknown"} {
				t.Run(outcome, func(t *testing.T) {
					reference := ref()
					mustExec(t, auth, `INSERT INTO db_documents(project_id,collection,doc_id,path,data) VALUES($1,'orders',$2,'orders/' || $2,jsonb_build_object('amount',7.5,'currency','USD','user_id',$3::text))`, project.ProjectID, outcome, buyer.ID.String())
					if outcome == "unknown" {
						p.fake.hook(merchant, "API_PURCHASE", func(w http.ResponseWriter, _ map[string]interface{}) bool {
							writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{})
							return true
						})
						defer p.fake.hook(merchant, "API_PURCHASE", nil)
					}
					before := p.fake.count(merchant, "")
					payload, err := json.Marshal(map[string]string{"base": p.base + "/v1", "key": project.Key, "session": session, "account": phone(), "reference": reference, "order": outcome, "outcome": outcome})
					if err != nil {
						t.Fatal("could not encode fixture input")
					}
					ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
					defer cancel()
					var child *exec.Cmd
					if lang == "node" {
						child = exec.CommandContext(ctx, "/opt/homebrew/bin/node", filepath.Join(dir, "app.mjs"))
					} else {
						child = exec.CommandContext(ctx, "/opt/homebrew/share/flutter/bin/dart", "--packages="+filepath.Join(dir, "package_config.json"), filepath.Join(dir, "app.dart"))
					}
					child.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=" + filepath.Join(dir, "tmp"), "CI=true", "DART_SUPPRESS_ANALYTICS=true"}
					child.Dir = dir
					child.Stdin = bytes.NewReader(payload)
					output, err := child.Output()
					if err != nil || string(output) != "verified" {
						t.Fatal("external application did not verify outcome")
					}
					if txStatus(t, p.env, project.ProjectID, "reference_id=$2 AND operation='purchase'", reference) != outcome {
						t.Fatal("stored result differs from consumer outcome")
					}
					if p.fake.count(merchant, "")-before != 1 {
						t.Fatal("expected exactly one Direct Purchase dispatch")
					}
					amounts := p.fake.amounts(merchant, "API_PURCHASE")
					if len(amounts) == 0 || amounts[len(amounts)-1] != "7.50" {
						t.Fatal("provider did not receive protected order amount")
					}
				})
			}
		})
	}
}
