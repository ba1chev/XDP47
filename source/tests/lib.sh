#!/usr/bin/env sh
# POSIX helpers for HTTP + JSON
set -eu

BASE_URL="${BASE_URL:-http://localhost:8080}"
TOKEN="${TOKEN:-devtoken123}"
TENANT="${TENANT:-alpha}"
CURL_BIN="${CURL_BIN:-curl}"
PYTHON_BIN="${PYTHON_BIN:-python}"

# Pick a working python interpreter (prefers $PYTHON_BIN, then python3).
if ! command -v "$PYTHON_BIN" >/dev/null 2>&1; then
  if command -v python3 >/dev/null 2>&1; then
    PYTHON_BIN=python3
  else
    die "python or python3 required for JSON parsing"
  fi
fi

die(){ printf "❌ %s\n" "$*" >&2; exit 1; }
log(){ printf "▶ %s\n" "$*" >&2; }
ok(){  printf "✅ %s\n" "$*" >&2; }

_http_auth() {
  method="$1"; path="$2"; body="${3:-}"
  out="$(mktemp)"; code=""
  if [ -n "$body" ]; then
    code=$(printf "%s" "$body" | "$CURL_BIN" -sS -X "$method" "$BASE_URL$path" \
      -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
      -w "%{http_code}" -o "$out" --data-binary @-)
  else
    code=$("$CURL_BIN" -sS -X "$method" "$BASE_URL$path" \
      -H "Authorization: Bearer $TOKEN" -w "%{http_code}" -o "$out")
  fi
  echo "$out:$code"
}
_http_pub() {
  method="$1"; path="$2"; body="${3:-}"
  out="$(mktemp)"; code=""
  if [ -n "$body" ]; then
    code=$(printf "%s" "$body" | "$CURL_BIN" -sS -X "$method" "$BASE_URL$path" \
      -H "Content-Type: application/json" -w "%{http_code}" -o "$out" --data-binary @-)
  else
    code=$("$CURL_BIN" -sS -X "$method" "$BASE_URL$path" \
      -w "%{http_code}" -o "$out")
  fi
  echo "$out:$code"
}

get()      { _http_auth GET "$1"; }
post()     { _http_auth POST "$1" "${2:-}"; }
get_pub()  { _http_pub  GET "$1"; }
post_pub() { _http_pub  POST "$1" "${2:-}"; }

assert_code(){ exp="$1"; got="$2"; [ "$got" = "$exp" ] || die "Expected HTTP $exp, got $got"; }

json_get(){
  key="$1"; file="$2"
  "$PYTHON_BIN" - "$key" "$file" <<'PY'
import sys, json
k=sys.argv[1]; p=sys.argv[2]
with open(p,'rb') as f: data=json.load(f)
def fetch(d, k):
    cur=d
    for part in k.split('.'):
        if isinstance(cur, list):
            try: cur=cur[int(part)]
            except: return ""
        else:
            cur = cur.get(part, None)
            if cur is None: return ""
    return cur
v=fetch(data,k)
if isinstance(v,(dict,list)): print(json.dumps(v))
elif v is None: print("")
else: print(v)
PY
}

json_len(){
  file="$1"
  "$PYTHON_BIN" - "$file" <<'PY'
import sys, json
with open(sys.argv[1],'rb') as f: d=json.load(f)
print(len(d) if isinstance(d,list) else 0)
PY
}

poll_json_field(){
  path="$1"; key="$2"; want="$3"; timeout="${4:-40}"; step=2
  t=0
  while [ "$t" -lt "$timeout" ]; do
    r=$(get "$path"); f="${r%:*}"; c="${r##*:}"; [ "$c" = "200" ] || die "poll $path -> $c"
    val=$(json_get "$key" "$f")
    [ "$val" = "$want" ] && { rm -f "$f"; return 0; }
    rm -f "$f"; sleep "$step"; t=$((t+step))
  done
  return 1
}
