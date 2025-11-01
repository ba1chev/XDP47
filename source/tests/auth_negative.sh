#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

r=$(post_pub "/api/rollouts" '{"tenant":"x","waves":1,"selector":{}}'); f="${r%:*}"; c="${r##*:}"
case "$c" in
  401|403) ok "unauthorized POST blocked (HTTP $c)";;
  *) die "expected 401/403 for unauth POST, got $c";;
esac
rm -f "$f"
