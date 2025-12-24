#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

r=$(post "/api/policies" "$(cat <<JSON
{"tenant":"$TENANT","name":"default-canary","require_ok":true,"skip_offline":true,"grace_seconds":90,
 "min_success_ratio":0.75,"max_failures_per_wave":0,"abort_on_zero_eligible":false}
JSON
)")
f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "Expected 200/201, got $c";; esac
PID=$(json_get "id" "$f"); rm -f "$f"
[ -n "$PID" ] || die "policy id missing"
ok "policy created: $PID"
printf "%s" "$PID" > "$(dirname "$0")/.last_policy"

r=$(get_pub "/api/policies"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
len=$(json_len "$f"); rm -f "$f"; [ "$len" -gt 0 ] || die "policies list empty"
ok "policies listed"
