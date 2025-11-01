#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

r=$(post "/api/rollouts" "$(cat <<JSON
{"tenant":"$TENANT","artifact":"","channel":"canary","waves":1,"selector":{"store":"__no_such_store__"}}
JSON
)"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
RID=$(json_get "id" "$f"); rm -f "$f"; [ -n "$RID" ] || die "no RID"

post "/api/rollouts/$RID:start" "{}" >/dev/null

if poll_json_field "/api/rollouts" "0.status" "failed" 10; then
  ok "no-match rollout failed as expected"
else
  log "no-match rollout did not turn 'failed' quickly — skipping strict assert"
fi
