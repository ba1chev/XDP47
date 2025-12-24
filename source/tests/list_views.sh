#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

for p in /api/devices /api/rollouts /api/artifacts /api/policies; do
  r=$(get_pub "$p"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
  len=$(json_len "$f")
  log "$p -> $len rows"
  rm -f "$f"
done
ok "core lists OK"
