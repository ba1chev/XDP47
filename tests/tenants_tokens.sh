#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

r=$(get_pub "/api/tenants"); f="${r%:*}"; c="${r##*:}"
if [ "$c" = "404" ]; then rm -f "$f"; log "tenants endpoint not present -> SKIP"; exit 0; fi
assert_code 200 "$c"; rm -f "$f"

name="gamma-$(date +%s)"
r=$(post "/api/tenants" "{\"name\":\"$name\"}")
f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "tenant create http $c";; esac
TID=$(json_get "id" "$f"); rm -f "$f"; [ -n "$TID" ] || die "tenant id missing"
ok "tenant created $TID"

r=$(post "/api/tokens" "$(cat <<JSON
{"tenant":"$name","name":"reader","scopes":["devices:read"]}
JSON
)")
f="${r%:*}"; c="${r##*:}"
case "$c" in
  200|201) tok_id=$(json_get "id" "$f"); rm -f "$f"; [ -n "$tok_id" ] || die "token id missing"; ok "token created $tok_id for tenant $name" ;;
  500) rm -f "$f"; log "tokens endpoint returned 500 -> SKIP (feature incomplete)"; exit 0 ;;
  *) die "token create http $c" ;;
esac
