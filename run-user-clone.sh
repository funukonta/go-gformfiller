#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PORT="9222"
DEBUG_URL="http://127.0.0.1:${PORT}/json/version"
CHROME_BIN="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
SOURCE_USER_DATA_DIR="$HOME/Library/Application Support/Google/Chrome"
SOURCE_PROFILE="Profile 1"
CLONE_USER_DATA_DIR="$HOME/.chrome-rod-profile-1"
CLONE_PROFILE_DIR="$CLONE_USER_DATA_DIR/$SOURCE_PROFILE"
CHROME_LOG="/tmp/chrome-profile-1-rod.log"
REFRESH_CLONE="${1:-}"

clone_profile() {
  echo "Preparing persistent clone for ${SOURCE_PROFILE}..."
  echo "Source: ${SOURCE_USER_DATA_DIR}"
  echo "Clone : ${CLONE_USER_DATA_DIR}"

  osascript -e 'quit app "Google Chrome"' >/dev/null 2>&1 || true
  pkill -f "Google Chrome" >/dev/null 2>&1 || true
  sleep 2

  rm -rf "$CLONE_USER_DATA_DIR"
  mkdir -p "$CLONE_PROFILE_DIR"

  if [[ -f "$SOURCE_USER_DATA_DIR/Local State" ]]; then
    cp "$SOURCE_USER_DATA_DIR/Local State" "$CLONE_USER_DATA_DIR/Local State"
  fi

  rsync -a \
    --exclude 'Cache' \
    --exclude 'Code Cache' \
    --exclude 'GPUCache' \
    --exclude 'GrShaderCache' \
    --exclude 'GraphiteDawnCache' \
    --exclude 'DawnGraphiteCache' \
    --exclude 'Service Worker/CacheStorage' \
    --exclude 'blob_storage' \
    --exclude 'Shared Dictionary' \
    --exclude '*-wal' \
    --exclude '*-shm' \
    --exclude '*-journal' \
    --exclude '*.tmp' \
    "$SOURCE_USER_DATA_DIR/$SOURCE_PROFILE/" "$CLONE_PROFILE_DIR/"
}

start_clone_chrome() {
  pkill -f "user-data-dir=$CLONE_USER_DATA_DIR" >/dev/null 2>&1 || true
  pkill -f "remote-debugging-port=${PORT}" >/dev/null 2>&1 || true
  sleep 1

  nohup "$CHROME_BIN" \
    --remote-debugging-port="$PORT" \
    --user-data-dir="$CLONE_USER_DATA_DIR" \
    --profile-directory="$SOURCE_PROFILE" \
    --no-first-run \
    --no-default-browser-check \
    >"$CHROME_LOG" 2>&1 &

  for _ in {1..30}; do
    if curl -fsS "$DEBUG_URL" >/dev/null 2>&1; then
      echo "Persistent cloned profile is ready on :${PORT}"
      return 0
    fi
    sleep 1
  done

  echo "Failed to start cloned Chrome profile on :${PORT}" >&2
  echo "See log: $CHROME_LOG" >&2
  exit 1
}

if [[ "$REFRESH_CLONE" == "--refresh" ]] || [[ ! -d "$CLONE_PROFILE_DIR" ]]; then
  clone_profile
else
  echo "Reusing existing cloned profile: $CLONE_USER_DATA_DIR"
  echo "Use ./run-user-clone.sh --refresh to rebuild it from Profile 1"
fi

start_clone_chrome

cd "$ROOT_DIR"
go run ./cmd/main.go
