#!/usr/bin/env bash
# Full backend regression with every database-gated and opt-in test enabled.
# Disposable fixtures only; refuses nothing to production because it never
# reads an application DATABASE_URL.
#
# Required:
#   P10_SOCKET                  the fixture cluster several tests pin by path
#   PURGE_SOCKET                <this checkout>/.run/p10/socket, port 55510, with
#                               databases prog10_security and prog13_collections:
#                               those tests pin it relative to themselves
#   OUT                         directory for the JSON log and summary
# Optional: S3_QUAL_ENDPOINT, S3_QUAL_ACCESS_KEY, S3_QUAL_SECRET_KEY
# Live provider approval is never inherited by this regression runner.
# Use the separate, owner-approved single-package command instead.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
: "${P10_SOCKET:?}" "${PURGE_SOCKET:?}" "${OUT:?}"
unset DATABASE_URL
unset LIVE_PROVIDERS API_KEY GPT_MODEL DEEPSEEK_API_KEY DEEPSEEK_MODEL CLOUD_NAME UPLOAD_PRESET \
    AFRICAS_TALKING_API_KEY AFRICAS_TALKING_USERNAME AFRICAS_TALKING_CALLER_ID AFRICAS_TALKING_SANDBOX
mkdir -p "$OUT"

p10() { echo "postgres:///$1?host=$P10_SOCKET&port=55510&user=postgres&sslmode=disable"; }
export AUTHZ_STORE_TEST_DSN="$(p10 prog15_authz)"
export MGMT_AUTH_TEST_DSN="$(p10 prog11_auth)"
export MGMT_COORDINATOR_TEST_DSN="$(p10 prog12_coordinator)"
export MGMT_CORE_TEST_DSN="$(p10 prog12_core)"
export PROG13_COLLECTIONS_TEST_DSN="$(p10 prog13_collections)"
export PROG13_RULES_TEST_DSN="$(p10 prog13_rules)"
export PROG14_INDEXES_TEST_DSN="$(p10 prog14_indexes)"
# Each gate accepts only its own database name pattern. Fixtures this run
# creates are dropped after a clean pass and kept for diagnosis otherwise.
created=()
for pair in "PROG14_QUERY_PLAN_TEST_DSN:prog_qa_query_plan" "MEDIA_TEST_DATABASE_URL:prog_qa_media_migration" \
  AUTH_CREDIT_TEST_DATABASE_URL:superso_credit_test AUTH_CREDIT_USAGE_TEST_DATABASE_URL:superso_credit_usage_test \
  AUTH_IDENTITY_TEST_DATABASE_URL:superso_identity_test AUTH_LEDGER_TEST_DATABASE_URL:superso_ledger_test \
  AUTH_OTP_TEST_DATABASE_URL:superso_otp_test AUTH_PROVIDER_TEST_DATABASE_URL:superso_provider_test \
  AUTH_TEMPLATE_TEST_DATABASE_URL:superso_template_test AUTH_UPGRADE_TEST_DATABASE_URL:superso_auth_upgrade_test \
  WEBSITE_SETTINGS_TEST_DATABASE_URL:superso_website_test STORAGE_TEST_DATABASE_URL:superso_storage_test; do
  db="${pair#*:}_$(openssl rand -hex 16)"
  createdb -h "$P10_SOCKET" -p 55510 -U postgres "$db"
  export "${pair%%:*}=$(p10 "$db")"
  created+=("$db")
done

export SUPERSO_SUSTAINED_LEASE_TEST=1 SUPERSO_MANAGEMENT_SDK_CONSUMERS=1

cd "$root/backend"
status=0
# Custody starts many embedded clusters, and cmd/api has wall-clock bounds that
# fail under parallel load: each runs alone.
# Only defer these three repository fixtures. Other PROG10 cases belong
# to the ordinary service and handler packages and must run there.
isolated='^(TestCollectionPurgeOwnedPostgres|TestPROG10IndexStatusRejectsKnownForeignUUID|TestPROG10CollectionDeletionUsesLiteralPrefix)$'
mapfile_pkgs="$("$root/local/go.sh" list ./... | grep -vE '/functions/custody$|/cmd/api$')"
"$root/local/go.sh" test -count=1 -p 4 -timeout 30m -skip "$isolated" -json $mapfile_pkgs >"$OUT/backend.jsonl" 2>"$OUT/backend.err" || status=1
"$root/local/go.sh" test -count=1 -timeout 30m -json ./internal/modules/functions/custody >"$OUT/custody.jsonl" 2>>"$OUT/backend.err" || status=1
"$root/local/go.sh" test -count=1 -timeout 30m -json ./cmd/api >"$OUT/api.jsonl" 2>>"$OUT/backend.err" || status=1
# Two opt-in cases must run alone; these results replace their earlier ones.
SUPERSO_NATIVE_HEARTBEAT_TEST=1 "$root/local/go.sh" test -count=1 -timeout=90s -json ./internal/managementcore \
  -run '^TestPGPreparedNativeDefaultHeartbeatAndPhysicalCompletion$' >"$OUT/heartbeat.jsonl" 2>>"$OUT/backend.err" || status=1
PROG13_COLLECTIONS_TEST_DSN="postgres:///prog13_collections?host=$PURGE_SOCKET&port=55510&user=postgres&sslmode=disable" \
  PROG10_TEST_DATABASE_URL="postgres:///prog10_security?host=$PURGE_SOCKET&port=55510&user=postgres&sslmode=disable" \
  "$root/local/go.sh" test -count=1 -json ./internal/modules/database/repository \
  -run "$isolated" >"$OUT/purge.jsonl" 2>>"$OUT/backend.err" || status=1

python3 -I - "$OUT" <<'PY' | tee "$OUT/summary.txt"
import collections, json, sys
out = sys.argv[1]
tests, packages, output = {}, {}, collections.defaultdict(list)
errors = []
passed_by_shard = set()
for name in ("backend.jsonl", "custody.jsonl", "api.jsonl", "heartbeat.jsonl", "purge.jsonl"):
    executed = 0
    for line in open(f"{out}/{name}"):
        try:
            e = json.loads(line)
        except ValueError:
            raise SystemExit(f"malformed test record in {name}")
        key = (e.get("Package"), e.get("Test"))
        if e["Action"] in ("pass", "fail", "skip"):
            if key[1] and e["Action"] == "pass":
                executed += 1
                passed_by_shard.add((name, *key))
            results = tests if key[1] else packages
            # A later dedicated pass supersedes an earlier skip, never a failure.
            if results.get(key) != "fail" and not (e["Action"] == "skip" and results.get(key) == "pass"):
                results[key] = e["Action"]
        elif e["Action"] == "output":
            output[key].append(e["Output"])
    if not executed:
        errors.append(name)
# A package pass can mean zero matching tests. Check the individual cases
# in both shards, including non-repository PROG10 tests.
required = {
    "repository": ["TestCollectionPurgeOwnedPostgres", "TestPROG10IndexStatusRejectsKnownForeignUUID",
                   "TestPROG10CollectionDeletionUsesLiteralPrefix"],
    "handler": ["TestPROG10RulesDeploymentBindsTypedDeveloperIdentity"],
    "service": ["TestPROG10DefaultLookupFailureCannotProvisionWeakerRules",
                "TestPROG10InitializationPreservesConfiguredRules"],
}
for module, cases in required.items():
    for case in cases:
        shard = "purge.jsonl" if module == "repository" else "backend.jsonl"
        if (shard, "superso.io/core/internal/modules/database/" + module, case) not in passed_by_shard:
            errors.append(module + "/" + case)
if ("heartbeat.jsonl", "superso.io/core/internal/managementcore",
        "TestPGPreparedNativeDefaultHeartbeatAndPhysicalCompletion") not in passed_by_shard:
    errors.append("dedicated heartbeat")
print("packages:", dict(collections.Counter(packages.values())))
print("tests:", dict(collections.Counter(tests.values())))
for (pkg, test), action in sorted(packages.items(), key=str):
    if action == "fail":
        print("FAIL PACKAGE", pkg)
for (pkg, test), action in sorted(tests.items()):
    if action in ("fail", "skip"):
        print(action.upper(), pkg.removeprefix("superso.io/core/"), test)
if errors:
    raise SystemExit(f"no executed passes for {errors}")
if "fail" in packages.values() or "fail" in tests.values():
    raise SystemExit("failed test or build")
if __import__("os").environ.get("REQUIRE_ALL_TESTS") == "1" and "skip" in tests.values():
    raise SystemExit("required qualification contains skipped tests")
PY
if [[ $status == 0 ]]; then
  for db in "${created[@]}"; do dropdb -h "$P10_SOCKET" -p 55510 -U postgres "$db"; done
fi
exit $status
