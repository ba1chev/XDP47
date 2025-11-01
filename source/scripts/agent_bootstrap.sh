#!/bin/sh
set -e

rand() {
  if command -v od >/dev/null 2>&1 && [ -r /dev/urandom ]; then
    v=$(od -An -N2 -tu2 /dev/urandom 2>/dev/null | tr -d ' ')
    [ -z "$v" ] && v=0
    echo $(( v % 32768 ))
  else
    echo $(( $(date +%s) % 32768 ))
  fi
}

pick() {
  csv="$1"
  set -- $(printf "%s" "$csv" | tr ',' ' ')
  n=$#
  [ "$n" -eq 0 ] && { echo ""; return; }
  r=$(rand)
  idx=$(( (r % n) + 1 ))
  eval "echo \${$idx}"
}

[ -n "$SIM_STORES" ]  || SIM_STORES="sofia-01 sofiа-02 plovdiv-01 varna-01 burgas-01"
[ -n "$SIM_ROLES" ]   || SIM_ROLES="kiosk pos display"
[ -n "$SIM_TRACKS" ]  || SIM_TRACKS="canary prod"
[ -n "$SIM_TENANTS" ] || SIM_TENANTS=""
[ -n "$SIM_DEVICE_PREFIX" ] || SIM_DEVICE_PREFIX="dev"

store=$(pick "$(printf "%s" "$SIM_STORES")")
role=$(pick  "$(printf "%s" "$SIM_ROLES")")
track=$(pick "$(printf "%s" "$SIM_TRACKS")")

host="${HOSTNAME:-$(cat /proc/sys/kernel/hostname 2>/dev/null || echo rnd)}"
suffix=$(printf "%s" "$host" | tr -dc 'a-zA-Z0-9' | tail -c 6 | tr '[:upper:]' '[:lower:]')

export XDP47_DEVICE_LABELS="store=${store},role=${role},track=${track},name=${SIM_DEVICE_PREFIX}-${store}-${role}-${suffix}"

if [ -n "$SIM_TENANTS" ]; then
  export XDP47_TENANT="$(pick "$(printf "%s" "$SIM_TENANTS")")"
fi

echo "== XDP47 bootstrap =="
echo " tenant:  ${XDP47_TENANT:-unset}"
echo " labels:  ${XDP47_DEVICE_LABELS}"
echo " control: ${XDP47_CONTROL_URL}"

exec /usr/local/bin/xdp47-agent