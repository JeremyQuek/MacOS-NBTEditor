#!/usr/bin/env bash
# Installs NBTEditor's project dependencies: the Wails CLI, a PATH entry for
# Go tools, and the Go module packages. Each is installed after a y/n prompt.
#
# It runs ./scripts/precheck.sh first and stops if a system requirement
# (macOS, Xcode Command Line Tools, Homebrew, Go) is missing.
# Pass -y to answer yes to every prompt (used by CI).

set -euo pipefail

WAILS_VERSION="v2.10.2"

ASSUME_YES=0
for arg in "$@"; do
  case "$arg" in
    -y | --yes) ASSUME_YES=1 ;;
    -h | --help)
      echo "Usage: ./scripts/setup.sh [-y]"
      echo "  -y, --yes   answer yes to every install prompt"
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

cd "$(dirname "$0")/.."

if ! ./scripts/precheck.sh >/dev/null 2>&1; then
  ./scripts/precheck.sh || true
  echo
  echo "setup.sh needs the system requirements above first."
  exit 1
fi

if [[ -t 1 ]]; then
  GREEN=$'\033[32m' DIM=$'\033[2m' BOLD=$'\033[1m' RESET=$'\033[0m'
else
  GREEN="" DIM="" BOLD="" RESET=""
fi

ok() { echo "  ${GREEN}✓${RESET} $*"; }
hint() { echo "    ${DIM}→${RESET} $*"; }

# ask "question" -> returns 0 for yes. Default is no; no terminal means no.
ask() {
  if [[ $ASSUME_YES -eq 1 ]]; then
    echo "  $1 [y/N] y (-y)"
    return 0
  fi
  if [[ ! -t 0 ]]; then
    echo "  $1 [y/N] n (no terminal; pass -y to accept)"
    return 1
  fi
  local reply
  read -r -p "  $1 [y/N] " reply
  [[ "$reply" =~ ^[Yy]([Ee][Ss])?$ ]]
}

echo "${GREEN}✓${RESET} System requirements met (./scripts/precheck.sh)"
echo
echo "${BOLD}Project dependencies…${RESET}"

gobin="$(go env GOBIN)"
[[ -n "$gobin" ]] || gobin="$(go env GOPATH)/bin"
wails_bin="$gobin/wails"

# Wails CLI, pinned
installed_wails=""
if [[ -x "$wails_bin" ]]; then
  installed_wails="$("$wails_bin" version 2>/dev/null | head -n1 || true)"
fi
if [[ "$installed_wails" == "$WAILS_VERSION" ]]; then
  ok "Wails $WAILS_VERSION"
else
  if [[ -n "$installed_wails" ]]; then
    question="Wails $installed_wails found, this project uses $WAILS_VERSION. Install $WAILS_VERSION?"
  else
    question="Wails CLI $WAILS_VERSION not found. Install it?"
  fi
  if ask "$question"; then
    go install "github.com/wailsapp/wails/v2/cmd/wails@$WAILS_VERSION"
    ok "Wails $("$wails_bin" version | head -n1)"
  else
    hint "Skipped. Install later:  go install github.com/wailsapp/wails/v2/cmd/wails@$WAILS_VERSION"
  fi
fi

# Go bin directory on PATH (the Makefile works without it; typing `wails` doesn't)
case ":$PATH:" in
  *":$gobin:"*) ok "$gobin is on your PATH" ;;
  *)
    path_line="export PATH=\"$gobin:\$PATH\""
    case "$(basename "${SHELL:-}")" in
      zsh) rc="$HOME/.zshrc" ;;
      bash) rc="$HOME/.bash_profile" ;;
      *) rc="" ;;
    esac
    if [[ -n "$rc" ]] && ask "$gobin is not on your PATH. Add it to $rc?"; then
      printf '\n# Go tools (added by NBTEditor setup)\n%s\n' "$path_line" >>"$rc"
      ok "Added to $rc (open a new terminal for it to apply)"
    else
      hint "Add this to your shell profile yourself:  $path_line"
    fi
    ;;
esac

# Go module packages
if ask "Download the project's Go packages now?"; then
  go mod download
  ok "Go packages downloaded"
else
  hint "Skipped. They will download on the first build."
fi

echo
echo "${GREEN}All set.${RESET} Next:  make dev"
