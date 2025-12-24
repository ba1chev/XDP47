#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

log "healthz"
r=$(get_pub "/healthz"); f="${r%:*}"; c="${r##*:}"
assert_code 200 "$c"
grep -qi '^ok$' "$f" || die "/healthz body != ok"
rm -f "$f"
ok "/healthz ok"

for p in /api/devices /api/rollouts /api/artifacts /api/policies; do
  r=$(get_pub "$p"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
  len=$(json_len "$f"); log "$p -> array len=$len"
  rm -f "$f"
done
ok "public GETs reachable"
