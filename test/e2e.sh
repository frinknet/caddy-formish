#!/bin/sh
# e2e test runner — boots the image ./build.sh produces and exercises the
# formish handler and markdown rendering.
#
#   sh test/e2e.sh
#
# E2E_IMAGE overrides the image (default: the NOTICE slug with a :test tag).
# E2E_UPDATE=1 rewrites test/e2e/fixtures/expected/ from the responses.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

TMP=$(mktemp -d /tmp/caddy-formish-e2e-XXXXXX)
PORT=9098
SLUG=$(sed -n 's/^Caddy Plugin: //p' ./NOTICE)
IMAGE="${E2E_IMAGE:-${SLUG}:test}"
CONTAINER_NAME="caddyformish-e2e-runner"
PASS=0
FAIL=0

cleanup() {
	timeout 20 docker rm -f "$CONTAINER_NAME" >/dev/null 2>&1 || true
	rm -rf "$TMP" 2>/dev/null || true
}
trap cleanup EXIT INT

pass() {
	PASS=$((PASS + 1))
	printf '  PASS: %s\n' "$1"
}

fail() {
	FAIL=$((FAIL + 1))
	printf '  FAIL: %s\n' "$1"
	if [ "$#" -gt 1 ]; then
		printf '    %s\n' "$2"
	fi
}

check_eq() {
	if [ "$2" = "$3" ]; then
		pass "$1"
	else
		fail "$1" "expected: $2, got: $3"
	fi
}

check_has() {
	if printf '%s' "$3" | grep -qF -- "$2"; then
		pass "$1"
	else
		fail "$1" "missing: $2"
	fi
}

check_absent() {
	if printf '%s' "$3" | grep -qF -- "$2"; then
		fail "$1" "unexpected: $2"
	else
		pass "$1"
	fi
}

check_file() {
	EXPECTED="test/e2e/fixtures/expected/$2"
	if [ "${E2E_UPDATE:-0}" = "1" ]; then
		mkdir -p "$(dirname "$EXPECTED")"
		cp "$TMP/body" "$EXPECTED"
	fi
	if cmp -s "$TMP/body" "$EXPECTED"; then
		pass "$1"
	else
		fail "$1" "body differs from expected/$2"
	fi
}

request() {
	REQ_PORT=$1
	REQ_PATH=$2
	STATUS=$(timeout 15 curl -sS --max-time 10 -o "$TMP/body" -w '%{http_code}' "http://127.0.0.1:$REQ_PORT$REQ_PATH" 2>/dev/null) || STATUS=000
}

body_has() {
	check_has "$1" "$2" "$(cat "$TMP/body" 2>/dev/null || true)"
}

body_absent() {
	check_absent "$1" "$2" "$(cat "$TMP/body" 2>/dev/null || true)"
}

wait_ready() {
	WAIT_PORT=$1
	WAIT_I=0
	while [ "$WAIT_I" -lt 40 ]; do
		if timeout 5 curl -sf --max-time 2 "http://127.0.0.1:$WAIT_PORT/index.html" >/dev/null 2>&1; then
			return 0
		fi
		WAIT_I=$((WAIT_I + 1))
		sleep 0.25
	done
	return 1
}

start_container() {
	START_CONFIG=$1
	START_WWW=$2
	START_PORT=$3
	timeout 60 docker run -d --no-healthcheck --name "$CONTAINER_NAME" \
		-v "$START_CONFIG:/etc/caddy/Caddyfile:ro" \
		-v "$START_WWW:/srv/www:ro" \
		-p "127.0.0.1:$START_PORT:80" \
		"$IMAGE" run --config /etc/caddy/Caddyfile --adapter caddyfile >/dev/null
}

validate_ok() {
	VALIDATE_DESC=$1
	VALIDATE_CFG=$2
	VALIDATE_STATUS=0
	VALIDATE_OUT=$(timeout 60 docker run --rm --entrypoint /bin/caddy \
		-v "$VALIDATE_CFG:/etc/caddy/Caddyfile:ro" \
		"$IMAGE" validate --config /etc/caddy/Caddyfile --adapter caddyfile 2>&1) || VALIDATE_STATUS=$?
	if [ "$VALIDATE_STATUS" -eq 0 ]; then
		pass "$VALIDATE_DESC"
	else
		fail "$VALIDATE_DESC" "$VALIDATE_OUT"
	fi
}

validate_fail() {
	VALIDATE_DESC=$1
	VALIDATE_CFG=$2
	VALIDATE_NEEDLE=$3
	VALIDATE_STATUS=0
	VALIDATE_OUT=$(timeout 60 docker run --rm --entrypoint /bin/caddy \
		-v "$VALIDATE_CFG:/etc/caddy/Caddyfile:ro" \
		"$IMAGE" validate --config /etc/caddy/Caddyfile --adapter caddyfile 2>&1) || VALIDATE_STATUS=$?
	if [ "$VALIDATE_STATUS" -ne 0 ] && printf '%s' "$VALIDATE_OUT" | grep -qF -- "$VALIDATE_NEEDLE"; then
		pass "$VALIDATE_DESC"
	else
		fail "$VALIDATE_DESC" "exit=$VALIDATE_STATUS output=$VALIDATE_OUT"
	fi
}

timeout 20 docker image inspect "$IMAGE" >/dev/null 2>&1 || {
	echo "test/e2e.sh: image $IMAGE not found; run ./build.sh first" >&2
	exit 1
}

# ── Fixtures ──────────────────────────────────────────────────────────────
cp test/e2e/fixtures/Caddyfile "$TMP/Caddyfile"
cp -R test/e2e/fixtures/www "$TMP/www"

# ── Test 0: image contents ────────────────────────────────────────────────
echo ""
echo "=== Test 0: image contents ==="

if ! VERSIONS=$(timeout 60 docker run --rm --entrypoint /bin/cat "$IMAGE" /usr/share/licenses/versions.txt 2>&1); then
	fail "read image versions" "$VERSIONS"
else
	WANT=$(sed -n 's/^require github.com\/caddyserver\/caddy\/v2 \(v[0-9][^ ]*\).*/\1/p' go.mod | head -1)
	GOT=$(printf '%s' "$VERSIONS" | sed -n 's/^github.com\/caddyserver\/caddy\/v2 \(v[0-9][^ ]*\).*/\1/p' | head -1)
	check_eq "caddy version matches go.mod" "$WANT" "$GOT"
fi

if ! MODULES=$(timeout 60 docker run --rm --entrypoint /bin/caddy "$IMAGE" list-modules 2>&1); then
	fail "list modules" "$MODULES"
else
	for module in http.handlers.formish http.handlers.templates.functions.formish; do
		if printf '%s' "$MODULES" | grep -qx "$module"; then
			pass "module $module is registered"
		else
			fail "module $module is registered"
		fi
	done
fi

# ── Start Caddy ───────────────────────────────────────────────────────────
echo ""
echo "=== Starting Caddy container ==="
start_container "$TMP/Caddyfile" "$TMP/www" "$PORT"
if ! wait_ready "$PORT"; then
	echo "test/e2e.sh: container did not become ready" >&2
	timeout 20 docker logs "$CONTAINER_NAME" 2>&1 | tail -n 40 >&2 || true
	exit 1
fi
echo "Caddy ready"

# ── Test 1: static file passthrough ───────────────────────────────────────
echo ""
echo "=== Test 1: static file passthrough ==="
request "$PORT" /index.html
check_eq "static file status" "200" "$STATUS"
body_has "static file body" "static page"
body_absent "static file has no form" "formish"
check_file "static file exact bytes" "index.html"

# ── Test 2: formish source rendered ───────────────────────────────────────
echo ""
echo "=== Test 2: formish source ==="
request "$PORT" /contact.formish
check_eq "formish source status" "200" "$STATUS"
body_has "formish body has form id" "contact"
body_has "formish body has field label" "Your name"
check_file "formish source exact bytes" "contact.html"

# ── Test 3: markdown with formish blocks ──────────────────────────────────
echo ""
echo "=== Test 3: markdown with formish ==="
request "$PORT" /index.md
check_eq "markdown status" "200" "$STATUS"
body_has "markdown body has heading" "caddy-formish demo"
body_has "markdown body has form" "contact"
check_file "markdown exact bytes" "index.html"

echo ""
echo "=============================================="
printf '  PASS: %d  FAIL: %d\n' "$PASS" "$FAIL"
echo "=============================================="
if [ "$FAIL" -ne 0 ]; then
	exit 1
fi
