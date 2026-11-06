#!/usr/bin/env bash
# =============================================================
# Superso Core — Backend dependency installer
# Run once from the backend directory:  bash setup.sh
# =============================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# ── Colour helpers ────────────────────────────────────────────
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'; CYAN='\033[0;36m'; NC='\033[0m'
ok()   { echo -e "${GREEN}✓${NC} $*"; }
info() { echo -e "${CYAN}→${NC} $*"; }
warn() { echo -e "${YELLOW}⚠${NC} $*"; }
die()  { echo -e "${RED}✗ ERROR:${NC} $*" >&2; exit 1; }

echo ""
echo -e "${CYAN}Superso Core — Go dependency setup${NC}"
echo "────────────────────────────────────"

# ── 1. Verify Go ─────────────────────────────────────────────
info "Checking Go installation..."
if ! command -v go &>/dev/null; then
  die "Go is not installed or not in PATH.\n    Install from: https://go.dev/dl/"
fi

GO_VERSION=$(go version | awk '{print $3}')
info "Found $GO_VERSION"

# Require Go 1.22+
MAJOR=$(echo "$GO_VERSION" | grep -oP 'go\K[0-9]+')
MINOR=$(echo "$GO_VERSION" | grep -oP 'go[0-9]+\.\K[0-9]+')
if [[ "$MAJOR" -lt 1 ]] || { [[ "$MAJOR" -eq 1 ]] && [[ "$MINOR" -lt 22 ]]; }; then
  die "Go 1.22 or newer is required (found $GO_VERSION)"
fi
ok "Go version OK"

# ── 2. go mod tidy ───────────────────────────────────────────
info "Running go mod tidy..."
go mod tidy
ok "go mod tidy complete — go.sum generated"

# ── 2b. go mod download ──────────────────────────────────────
info "Running go mod download..."
go mod download
ok "go mod download complete — module cache populated"

# ── 3. Verify required direct dependencies ───────────────────
info "Verifying required packages are present in go.sum..."

REQUIRED=(
  "github.com/gofiber/fiber/v2"
  "github.com/golang-jwt/jwt/v5"
  "github.com/google/uuid"
  "github.com/joho/godotenv"
  "github.com/jackc/pgx/v5"
  "golang.org/x/crypto"
)

ALL_OK=true
for pkg in "${REQUIRED[@]}"; do
  if grep -q "^${pkg}" go.sum; then
    ok "$pkg"
  else
    warn "MISSING in go.sum: $pkg"
    ALL_OK=false
  fi
done

if [[ "$ALL_OK" == false ]]; then
  die "Some packages are missing. Run 'go get <package>' for each one above."
fi

# ── 4. go build ──────────────────────────────────────────────
info "Building all packages (go build ./...)..."
go build ./...
ok "Build succeeded — no compile errors"

# ── 5. Summary ───────────────────────────────────────────────
echo ""
echo -e "${GREEN}All done.${NC} Dependencies installed and project compiles cleanly."
echo ""
echo "Next steps:"
echo "  1. Copy backend/.env.example → backend/.env and fill in your values"
echo "  2. Run the migration:  psql \"\$DATABASE_URL\" -f migrations/001_create_admins_table.sql"
echo "  3. Start the server:   go run ./cmd/api"
echo ""
