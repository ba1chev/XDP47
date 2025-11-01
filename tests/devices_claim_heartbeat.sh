#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

r=$(get_pub "/api/devices"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
have=$(json_len "$f"); rm -f "$f"

if [ "$have" -gt 0 ]; then
  ok "devices already present ($have) – skipping claim"
  exit 0
fi

payload=$(cat <<JSON
{"tenant":"$TENANT","labels":{"role":"kiosk","store":"lab-01","track":"canary","name":"test-lab-kiosk-01"}}
JSON
)
r=$(post "/api/devices/claim" "$payload"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
id=$(json_get "id" "$f"); [ -n "$id" ] || id=$(json_get "device_id" "$f")
rm -f "$f"
[ -n "$id" ] || die "claim did not return id"
ok "claimed device $id"

hb='{"status":"ok","cpu":5.0,"mem":42.0,"tags":{"agent":"test"}}'
r=$(post "/api/devices/$id/heartbeat" "$hb"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"; rm -f "$f"
ok "heartbeat accepted for $id"
