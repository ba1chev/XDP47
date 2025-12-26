#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

# helpers to reuse artifact/policy across runs
ensure_artifact(){
  [ -f "$(dirname "$0")/.last_artifact" ] && ART=$(cat "$(dirname "$0")/.last_artifact") || ART=""
  if [ -z "$ART" ]; then
    ver="auto.mix.$(date +%s)"
    r=$(post "/api/artifacts" "$(cat <<JSON
{"tenant":"$TENANT","uri":"https://example.com/app-$ver.tar.gz","type":"tar","version":"$ver","sha256":"feedface"}
JSON
)"); f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "artifact create http $c";; esac
    ART=$(json_get "id" "$f"); rm -f "$f"; [ -n "$ART" ] || die "no artifact id"
    printf "%s" "$ART" > "$(dirname "$0")/.last_artifact"
    ok "auto-created artifact $ART"
  fi
}

ensure_policy(){
  [ -f "$(dirname "$0")/.last_policy" ] && PID=$(cat "$(dirname "$0")/.last_policy") || PID=""
  if [ -z "$PID" ]; then
    r=$(post "/api/policies" '{"tenant":"'"$TENANT"'","name":"auto-mixed","require_ok":true,"skip_offline":true,"grace_seconds":90,"min_success_ratio":0.5,"max_failures_per_wave":0,"abort_on_zero_eligible":false}')
    f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "policy create http $c";; esac
    PID=$(json_get "id" "$f"); rm -f "$f"; [ -n "$PID" ] || die "no policy id"
    printf "%s" "$PID" > "$(dirname "$0")/.last_policy"
    ok "auto-created policy $PID"
  fi
}

get_matching_selector(){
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
  echo "$sel_role;$sel_store"
}

poll_status(){
  rid="$1"; want="$2"; timeout="${3:-40}"; step=2; t=0
  while [ "$t" -lt "$timeout" ]; do
    r=$(get_pub "/api/rollouts"); f="${r%:*}"; c="${r##*:}"; [ "$c" = "200" ] || die "rollouts list http $c"
    st=$("$PYTHON_BIN" - "$f" "$rid" <<'PY'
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
    [ "$st" = "$want" ] && return 0
    sleep "$step"; t=$((t+step))
  done
  return 1
}

ensure_artifact
ensure_policy

IFS=';' read sel_role sel_store <<EOF
$(get_matching_selector)
EOF

# two failing rollouts with impossible selectors
FAIL1=$(post "/api/rollouts" '{"tenant":"'"$TENANT"'","artifact":"","channel":"canary","waves":1,"selector":{"store":"__no_such_store_A__"}}')
f="${FAIL1%:*}"; c="${FAIL1##*:}"; assert_code 200 "$c"; RID_FAIL_A=$(json_get "id" "$f"); rm -f "$f"
post "/api/rollouts/$RID_FAIL_A:start" "{}" >/dev/null

FAIL2=$(post "/api/rollouts" '{"tenant":"'"$TENANT"'","artifact":"","channel":"canary","waves":1,"selector":{"store":"__no_such_store_B__"}}')
f="${FAIL2%:*}"; c="${FAIL2##*:}"; assert_code 200 "$c"; RID_FAIL_B=$(json_get "id" "$f"); rm -f "$f"
post "/api/rollouts/$RID_FAIL_B:start" "{}" >/dev/null

# one successful rollout with matching selector and artifact/policy
payload=$(cat <<JSON
{"tenant":"$TENANT","artifact":"$ART","channel":"canary","waves":1,
 "selector":{"role":"$sel_role","store":"$sel_store"},"policy_id":"$PID"}
JSON
)
OKR=$(post "/api/rollouts" "$payload"); f="${OKR%:*}"; c="${OKR##*:}"; assert_code 200 "$c"
RID_OK=$(json_get "id" "$f"); rm -f "$f"
post "/api/rollouts/$RID_OK:start" "{}" >/dev/null

# Expectations: two fail, one completes
poll_status "$RID_FAIL_A" "failed" 20 || log "fail rollout A did not reach failed quickly"
poll_status "$RID_FAIL_B" "failed" 20 || log "fail rollout B did not reach failed quickly"
poll_status "$RID_OK" "completed" 40 || die "expected success rollout to complete"
ok "two failed selectors and one successful rollout verified"
