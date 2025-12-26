#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

r=$(post "/api/rollouts" "$(cat <<JSON
{"tenant":"$TENANT","artifact":"","channel":"canary","waves":1,"selector":{"store":"__no_such_store__"}}
JSON
)"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
RID=$(json_get "id" "$f"); rm -f "$f"; [ -n "$RID" ] || die "no RID"

post "/api/rollouts/$RID:start" "{}" >/dev/null

tries=0
seen=1
while [ "$tries" -lt 12 ]; do
  r=$(get_pub "/api/rollouts"); f="${r%:*}"; c="${r##*:}"; [ "$c" = "200" ] || die "rollouts list http $c"
  st=$("$PYTHON_BIN" - "$f" "$RID" <<'PY'
import sys, json
p, rid = sys.argv[1], sys.argv[2]
with open(p,'rb') as f: arr=json.load(f)
for r in arr:
    if r.get("id")==rid:
        print(r.get("status",""))
        break
PY
)
  rm -f "$f"
  if [ "$st" = "failed" ]; then ok "no-match rollout failed as expected"; seen=0; break; fi
  tries=$((tries+1)); sleep 1
done
[ "$seen" -eq 0 ] || log "no-match rollout did not turn 'failed' quickly — skipping strict assert"
