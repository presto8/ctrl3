#!/usr/bin/env bash
# Usage: bash tests/x11-integration.sh /absolute/path/to/ctrl3
# Requires xvfb-run, Xvfb, xauth, and xdotool on PATH.
set -euo pipefail

binary=$(realpath "${1:?pass the path to the ctrl3 binary}")
if [[ ${CTRL3_TEST_IN_XVFB:-} != 1 ]]; then
  export CTRL3_TEST_IN_XVFB=1
  exec xvfb-run -a -s '-screen 0 800x600x24 -nolisten tcp' bash "$0" "$binary"
fi

tmp=$(mktemp -d)
pid=
cleanup() {
  if [[ -n "$pid" ]]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT

# A client with a wrong cookie must not connect to this authenticated server.
touch "$tmp/wrong-auth"
xauth -f "$tmp/wrong-auth" add "$DISPLAY" MIT-MAGIC-COOKIE-1 00000000000000000000000000000000
if XAUTHORITY="$tmp/wrong-auth" "$binary" >"$tmp/rejected" 2>&1; then
  echo 'FAIL: wrong X11 cookie was accepted' >&2
  exit 1
fi
if ! grep -q 'X connection refused' "$tmp/rejected"; then
  cat "$tmp/rejected" >&2
  echo 'FAIL: wrong-cookie test did not reach X11 authentication' >&2
  exit 1
fi
if XAUTHORITY="$tmp/missing-auth" "$binary" >"$tmp/rejected" 2>&1; then
  echo 'FAIL: missing X11 cookie was accepted' >&2
  exit 1
fi
if ! grep -q 'X connection refused' "$tmp/rejected"; then
  cat "$tmp/rejected" >&2
  echo 'FAIL: missing-cookie test did not reach X11 authentication' >&2
  exit 1
fi

cat >"$tmp/action" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$@" >"$CTRL3_TEST_RESULT"
EOF
chmod +x "$tmp/action"
export CTRL3_TEST_RESULT="$tmp/result"
"$binary" "$tmp/action" 'first argument' 'second argument' >"$tmp/ctrl3.log" 2>&1 &
pid=$!
sleep 1
if ! kill -0 "$pid" 2>/dev/null; then
  cat "$tmp/ctrl3.log" >&2
  echo 'FAIL: ctrl3 exited before receiving keys' >&2
  exit 1
fi
xdotool key --delay 80 Control_L Control_L Control_L
for _ in {1..30}; do
  [[ -f "$CTRL3_TEST_RESULT" ]] && break
  sleep 0.1
done
printf '%s\n' 'first argument' 'second argument' >"$tmp/expected"
if ! cmp -s "$tmp/expected" "$CTRL3_TEST_RESULT"; then
  cat "$tmp/ctrl3.log" >&2
  echo 'FAIL: command did not receive the expected arguments' >&2
  exit 1
fi
echo 'PASS: authenticated X11 Ctrl taps, command arguments, and invalid-cookie rejection'
