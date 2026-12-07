package credit

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

// PLAT-02: the dashboard readiness uses the same rules as Reserve, reports a
// specific reason when sending is blocked, and the list endpoint no longer
// reports a constant "blocked".
func TestLedgerReadinessPostgres(t *testing.T) {
	db, _ := gateDB(t)
	ctx := context.Background()
	m, actor := NewManager(db), uuid.New()
	now := time.Now().UTC()
	p := smsProject(t, db).ProjectID

	want := func(step, reason string) {
		t.Helper()
		got, err := m.ProjectReadiness(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		if got.BlockedReason != reason || got.SendReady != (reason == "") {
			t.Fatalf("%s: want reason %q, got %+v", step, reason, got)
		}
	}

	want("no account", ReadyNoAccount)
	acc, err := m.CreateAccount(ctx, p, actor, NewAccount{AccountRef: "hormuud-note-project", Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	id := acc.Account.ID
	want("created disabled", ReadyAccountDisabled)
	enable := AccountSettings{Enabled: true}
	if _, err = m.UpdateAccount(ctx, p, actor, id, enable); err != nil {
		t.Fatal(err)
	}
	want("no package", ReadyNoPackage)

	// An expired package cannot fund sends.
	if _, err = m.AddPackage(ctx, p, actor, id, Package{PurchasedCredits: 5, Currency: "USD", PurchasedAt: now.Add(-100 * 24 * time.Hour), ExpiresAt: now.Add(-time.Hour), SourceNote: "old-invoice"}); err != nil {
		t.Fatal(err)
	}
	want("only expired package", ReadyPackageExpired)

	// The package the owner recorded: 1,000 credits, USD 15, 3 months.
	if _, err = m.AddPackage(ctx, p, actor, id, Package{PurchasedCredits: 1000, PurchaseMinorUnits: 1500, Currency: "USD", PurchasedAt: now.Add(-time.Hour), ExpiresAt: now.AddDate(0, 3, 0), SourceNote: "invoice-1000"}); err != nil {
		t.Fatal(err)
	}
	want("no tariff", ReadyNoTariff)
	if _, err = m.PutTariff(ctx, p, actor, id, Tariff{DestinationPrefix: "+252", TariffVersion: "v1", CreditsPerSegment: 1, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	want("disabled tariff only", ReadyNoTariff)
	detail, err := m.PutTariff(ctx, p, actor, id, Tariff{DestinationPrefix: "+252", TariffVersion: "v1", CreditsPerSegment: 1, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	want("configured", "")
	if !detail.SendReady || detail.BlockedReason != "" || detail.Balance.Available != 1000 {
		t.Fatalf("detail must agree with project readiness: %+v", detail)
	}

	// A recorded provider balance (999) is informational: it neither creates
	// nor removes spendable credits, and readiness is unchanged.
	detail, err = m.Reconcile(ctx, p, actor, id, Reconciliation{ProviderConfirmedBalance: 999, ObservedAt: now.Add(-time.Minute), SourceNote: "Hormuud dashboard"})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Balance.Available != 1000 || detail.Balance.Purchased != 1000 || detail.Balance.ProviderConfirmedBalance == nil || *detail.Balance.ProviderConfirmedBalance != 999 || !detail.SendReady {
		t.Fatalf("reconciliation must stay separate from the local estimate: %+v", detail.Balance)
	}

	// Fully reserved package: insufficient credits.
	if _, err = db.Exec(`UPDATE auth_sms_credit_packages SET purchased_credits=1 WHERE account_id=$1 AND source_note='invoice-1000'`, id); err != nil {
		t.Fatal(err)
	}
	store, err := NewGate(db).Ledger(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Reserve(ctx, Request{AccountID: id, ProjectID: p, RequestID: "readiness-0001", Destination: "+252615000001", Segments: 1}); err != nil {
		t.Fatal(err)
	}
	want("no unreserved credits", ReadyInsufficient)
	// One credit left but the cheapest enabled tariff costs two: not funded.
	if _, err = db.Exec(`UPDATE auth_sms_credit_packages SET purchased_credits=2 WHERE account_id=$1 AND source_note='invoice-1000'`, id); err != nil {
		t.Fatal(err)
	}
	if _, err = m.PutTariff(ctx, p, actor, id, Tariff{DestinationPrefix: "+252", TariffVersion: "v2", CreditsPerSegment: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	want("remaining below cheapest tariff", ReadyInsufficient)
	if _, err = store.Reserve(ctx, Request{AccountID: id, ProjectID: p, RequestID: "readiness-0003", Destination: "+252615000003", Segments: 1}); err != ErrInsufficient {
		t.Fatalf("readiness and Reserve must agree, Reserve returned %v", err)
	}
	if _, err = store.Reserve(ctx, Request{AccountID: id, ProjectID: p, RequestID: "readiness-0002", Destination: "+252615000002", Segments: 1}); err != ErrInsufficient {
		t.Fatalf("readiness and Reserve must agree, Reserve returned %v", err)
	}

	// Caps not enforced (hard_stop off) is refused by Reserve, so not ready.
	if _, err = db.Exec(`UPDATE auth_sms_credit_packages SET purchased_credits=1000 WHERE account_id=$1 AND source_note='invoice-1000'`, id); err != nil {
		t.Fatal(err)
	}
	want("funded again", "")
	if _, err = db.Exec(`UPDATE auth_sms_credit_accounts SET hard_stop=FALSE WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	want("hard stop off", ReadyCapsNotEnforced)
	if _, err = db.Exec(`UPDATE auth_sms_credit_accounts SET hard_stop=TRUE WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}

	// Disabling the ledger blocks again; another project never sees it.
	if _, err = m.UpdateAccount(ctx, p, actor, id, AccountSettings{}); err != nil {
		t.Fatal(err)
	}
	want("disabled again", ReadyAccountDisabled)
	other := smsProject(t, db).ProjectID
	if got, err := m.ProjectReadiness(ctx, other); err != nil || got.BlockedReason != ReadyNoAccount {
		t.Fatalf("project isolation: %+v %v", got, err)
	}
}
