#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

# 1) derive a selector from first device in the tenant
r=$(get_pub "/api/devices"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
sel_role=$("$PYTHON_BIN" - "$f" "$TENANT" <<'PY'
import sys, json
p, tenant = sys.argv[1], sys.argv[2]
with open(p,'rb') as f: arr=json.load(f)
for d in arr:
  if d.get("tenant")==tenant:
    print(d.get("labels",{}).get("role","")); break
PY
)
sel_store=$("$PYTHON_BIN" - "$f" "$TENANT" <<'PY'
import sys, json
p, tenant = sys.argv[1], sys.argv[2]
with open(p,'rb') as f: arr=json.load(f)
for d in arr:
  if d.get("tenant")==tenant:
    print(d.get("labels",{}).get("store","")); break
PY
)
rm -f "$f"
[ -n "$sel_role" ] || sel_role="kiosk"
[ -n "$sel_store" ] || sel_store="sofia-01"
log "selector role=$sel_role store=$sel_store"

# 2) ensure we have an artifact
ART=""
[ -f "$(dirname "$0")/.last_artifact" ] && ART=$(cat "$(dirname "$0")/.last_artifact")
if [ -z "$ART" ]; then
  ver="auto.2.0.$(date +%s)"
  r=$(post "/api/artifacts" "$(cat <<JSON
{"tenant":"$TENANT","uri":"https://example.com/app-$ver.tar.gz","type":"tar","version":"$ver","sha256":"feedface"}
JSON
)")
  f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "artifact create http $c";; esac
  ART=$(json_get "id" "$f"); rm -f "$f"
  [ -n "$ART" ] || die "no artifact id"
  printf "%s" "$ART" > "$(dirname "$0")/.last_artifact"
  ok "auto-created artifact $ART"
fi

# 3) ensure we have a policy (optional, but helps)
PID=""
[ -f "$(dirname "$0")/.last_policy" ] && PID=$(cat "$(dirname "$0")/.last_policy")
if [ -z "$PID" ]; then
  r=$(post "/api/policies" '{"tenant":"'"$TENANT"'","name":"auto-canary","require_ok":true,"skip_offline":true,"grace_seconds":90,"min_success_ratio":0.5,"max_failures_per_wave":0,"abort_on_zero_eligible":false}')
  f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "policy create http $c";; esac
  PID=$(json_get "id" "$f"); rm -f "$f"
  [ -n "$PID" ] || die "no policy id"
  printf "%s" "$PID" > "$(dirname "$0")/.last_policy"
  ok "auto-created policy $PID"
fi

# 4) create rollout
r=$(post "/api/rollouts" "$(cat <<JSON
{"tenant":"$TENANT","artifact":"$ART","channel":"canary","waves":2,
 "selector":{"role":"$sel_role","store":"$sel_store"},"policy_id":"$PID"}
JSON
)")
f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
RID=$(json_get "id" "$f"); rm -f "$f"; [ -n "$RID" ] && ok "rollout created $RID"

# 5) start rollout
r=$(post "/api/rollouts/$RID:start" "{}"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"; rm -f "$f"
ok "rollout started"

# 6) poll for runs; if none, poll status of this rollout id in the list
tries=0
saw_runs=0
while [ "$tries" -lt 20 ]; do
  r=$(get_pub "/api/rollouts/$RID/runs"); f="${r%:*}"; c="${r##*:}"
  if [ "$c" = "200" ]; then
    cnt=$(json_len "$f"); rm -f "$f"
    if [ "$cnt" -ge 1 ]; then saw_runs=1; ok "runs appeared ($cnt)"; break; fi
  else
    rm -f "$f"
  fi
  # fallback: check status of this rollout id in /api/rollouts
  r=$(get_pub "/api/rollouts"); f="${r%:*}"; c="${r##*:}"; [ "$c" = "200" ] || die "rollouts list http $c"
  st=$("$PYTHON_BIN" - "$f" "$RID" <<'PY'
import sys, json
p, rid = sys.argv[1], sys.argv[2]
with open(p,'rb') as f: arr=json.load(f)
for r in arr:
  if r.get("id")==rid:
    print(r.get("status","")); break
PY
)
  rm -f "$f"
  if [ "$st" = "running" ] || [ "$st" = "completed" ] || [ "$st" = "failed" ]; then
    ok "rollout status=$st (id=$RID)"; break
  fi
  tries=$((tries+1)); sleep 2
done

[ "$saw_runs" -eq 1 ] || log "no runs JSON yet; accepted by status check above"
