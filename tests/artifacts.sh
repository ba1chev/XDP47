#!/usr/bin/env sh
set -eu
. "$(dirname "$0")/lib.sh"

ver="2.0.$(date +%s)"
r=$(post "/api/artifacts" "$(cat <<JSON
{"tenant":"$TENANT","uri":"https://example.com/app-$ver.tar.gz","type":"tar","version":"$ver","sha256":"feedface","metadata":{"notes":"test-$ver"}}
JSON
)")
f="${r%:*}"; c="${r##*:}"; case "$c" in 200|201) :;; *) die "Expected 200/201, got $c";; esac
ART=$(json_get "id" "$f"); rm -f "$f"
[ -n "$ART" ] || die "artifact id missing"
ok "artifact created: $ART"

r=$(get_pub "/api/artifacts"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
len=$(json_len "$f"); [ "$len" -gt 0 ] || die "artifacts list empty"; rm -f "$f"
ok "artifacts listed"

r=$(get_pub "/api/artifacts/$ART"); f="${r%:*}"; c="${r##*:}"; assert_code 200 "$c"
u=$(json_get "uri" "$f"); rm -f "$f"; [ -n "$u" ] || die "artifact get missing uri"
ok "artifact retrievable"
printf "%s" "$ART" > "$(dirname "$0")/.last_artifact"
