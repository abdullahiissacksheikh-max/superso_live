package tests

import (
	"net/http"
	"testing"

	paymentdto "superso.io/core/internal/modules/payment/dto"
)

// A Direct-only merchant may observe a locally unresolved purchase even when
// the provider enquiry is unavailable. Replaying the original keeps its reservation.
func TestDirectOnlyUnresolvedReplay(t *testing.T) {
	p := getPayEnv(t)
	auth := getEnv(t)
	project := newTenant(t, auth)
	user := newUser(t, auth, project)
	headers := hdr(project.Key, login(t, auth, project, user).Access)
	merchant := "M" + project.ProjectID.String()[:8]
	_, err := p.pay.SaveGateway(t.Context(), project.ProjectID, paymentdto.SaveGatewayRequest{
		MerchantUID: merchant, APIUserID: "fixture", APIKey: "synthetic-only",
		APIURL: p.fake.srv.URL, Environment: "sandbox", Currency: "USD",
	})
	if err != nil {
		t.Fatal("Direct-only gateway creation failed")
	}
	if err = p.pay.UpdateGatewayStatus(t.Context(), project.ProjectID, paymentdto.UpdateGatewayStatusRequest{Status: "active"}); err != nil {
		t.Fatal("Direct-only activation failed")
	}
	p.fake.hook(merchant, "API_PURCHASE", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{})
		return true
	})
	defer p.fake.hook(merchant, "API_PURCHASE", nil)

	reference := ref()
	body := map[string]interface{}{"phone": phone(), "amount": 4, "currency": "USD", "reference_id": reference}
	purchase := func() resp { return call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, headers) }
	first := purchase()
	if first.Status != http.StatusOK || dataStr(first, "status") != "unknown" {
		t.Fatal("incomplete original result did not remain unknown")
	}
	var id, reservation string
	err = p.db.QueryRow(`SELECT id, idempotency_key FROM payment_transactions
		WHERE project_id=$1 AND user_id=$2 AND reference_id=$3 AND operation='purchase' AND status='unknown'`,
		project.ProjectID, user.ID.String(), reference).Scan(&id, &reservation)
	if err != nil || id == "" || reservation == "" {
		t.Fatal("owned unresolved reservation missing")
	}
	checkLocal := func() {
		t.Helper()
		r := call(t, p.env, http.MethodGet, "/v1/payment/transaction/"+id, nil, headers)
		if r.Status != http.StatusOK || dataStr(r, "reference_id") != reference || dataStr(r, "status") != "unknown" || r.data()["raw_response"] != nil {
			t.Fatal("owner could not read the redacted local unresolved original")
		}
	}
	checkLocal()
	status := call(t, p.env, http.MethodGet, "/v1/payment/status?reference_id="+reference, nil, headers)
	if status.Status != http.StatusServiceUnavailable {
		t.Fatalf("Direct-only provider enquiry returned %d", status.Status)
	}
	retry := purchase()
	if retry.Status != http.StatusConflict || retry.errCode() != "IN_PROGRESS" {
		t.Fatal("replay did not retain the outstanding original")
	}
	checkLocal()
	var total, matching int
	err = p.db.QueryRow(`SELECT count(*),count(*) FILTER (WHERE id=$3 AND user_id=$4
		AND idempotency_key=$5 AND status='unknown' AND operation='purchase')
		FROM payment_transactions WHERE project_id=$1 AND reference_id=$2`,
		project.ProjectID, reference, id, user.ID.String(), reservation).Scan(&total, &matching)
	if err != nil || total != 1 || matching != 1 || p.fake.count(merchant, "API_PURCHASE") != 1 || p.fake.count(merchant, "") != 1 {
		t.Fatal("reservation changed or an extra provider request was dispatched")
	}
}
