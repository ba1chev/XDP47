#!/usr/bin/env sh
set -eu

DIR="$(cd "$(dirname "$0")" && pwd)"

pass=0; fail=0
run(){
  name="$1"
  echo "=========================="
  echo "RUN $name"
  echo "=========================="
  if sh "$name"; then
    echo "OK  $name"; pass=$((pass+1))
  else
    echo "FAIL $name"; fail=$((fail+1))
  fi
}

run "$DIR/health.sh"
run "$DIR/devices_claim_heartbeat.sh"
run "$DIR/artifacts.sh"
run "$DIR/policies.sh"
run "$DIR/rollouts_happy.sh"
run "$DIR/rollouts_no_match.sh"
run "$DIR/rollouts_mixed.sh"
run "$DIR/auth_negative.sh"
run "$DIR/tenants_tokens.sh"
run "$DIR/list_views.sh"

echo "--------------------------"
echo "Passed: $pass  Failed: $fail"
[ "$fail" -eq 0 ]
