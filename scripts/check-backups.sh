#!/usr/bin/env bash
# Run with Bash on Linux from an AdminitY checkout with Go dependencies.
# Only uses disposable, empty SQLite installations. No external service.
set -euo pipefail
umask 077
tmp=$(mktemp -d)
echo "Temporary test directories and logs: $tmp"
binary="$tmp/adminity"
go build -buildvcs=false -o "$binary" ./cmd/adminity
cd "$tmp"
mkdir -p "$tmp/home"
app() {
  env -i PATH="$PATH" HOME="$tmp/home" ADMINITY_ENV=production ADMINITY_DEMO=0 \
    ADMINITY_DATA="$data" ADMINITY_DSN="sqlite://$db" "$binary" "$@"
}
issues=0
for mode in default custom; do
  data="$tmp/$mode/data"
  mkdir -p "$data"
  db="$data/adminity.db"
  if [[ "$mode" == custom ]]; then db="$tmp/custom/crm-company.db"; fi
  app adminity:install
  test -s "$db"
  echo "Source database: $db"
  app adminity:disaster-backup --output "$tmp/$mode.tar.gz"
  tar -tzf "$tmp/$mode.tar.gz"
  app adminity:disaster-restore --input "$tmp/$mode.tar.gz" --target "$tmp/$mode/restore" --key-file "$data/.app_key"
  count=$(find "$tmp/$mode/restore" -type f -name '*.db' | wc -l)
  echo "$mode: $count of 3 database files restored"
  if [[ "$count" -ne 3 ]]; then issues=$((issues+1)); fi
done
# Use a real minute boundary to exercise the scheduler, not just its settings.
data="$tmp/two-orgs"
db="$data/adminity.db"
mkdir -p "$data"
cat > "$data/tenants.json" <<'JSON'
{"label":"Organization","tenants":[{"id":"org-a","name":"Org A","datasets":["sales_org_a"]},{"id":"org-b","name":"Org B","datasets":["sales_org_b"]}],"memberships":{"alice":["org-a"],"bob":["org-b"]}}
JSON
app adminity:install
port=$(python3 -c 'import socket; s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
schedule=$(date -u -d '+70 seconds' '+%H:%M')
env -i PATH="$PATH" HOME="$tmp/home" ADMINITY_ENV=production ADMINITY_DEMO=0 \
  ADMINITY_DATA="$data" ADMINITY_BACKUP_SCHEDULE="$schedule" APP_URL="http://127.0.0.1:$port" \
  "$binary" serve --host 127.0.0.1 --port "$port" > "$tmp/server.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
echo "Waiting for scheduled backup at $schedule UTC..."
for _ in {1..85}; do
  if compgen -G "$data/backups/*.json" >/dev/null; then sleep 3; break; fi
  sleep 1
done
if ! python3 - "$data" <<'PY'
import json,sys,pathlib
got={}
for f in pathlib.Path(sys.argv[1],"backups").glob("*.json"):
    d=json.loads(f.read_text())
    got[d["tenant"]]=sorted(d["datasets"])
print("Scheduled tenant and dataset keys:",got)
sys.exit(got!={"org-a":["sales_org_a"],"org-b":["sales_org_b"]})
PY
then issues=$((issues+1)); fi
echo "Failed checks: $issues"
exit "$issues"
