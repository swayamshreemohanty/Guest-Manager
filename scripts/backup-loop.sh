#!/bin/sh
# Nightly pg_dump at 02:00 container time; prunes dumps older than KEEP_DAYS.
set -eu
KEEP_DAYS="${KEEP_DAYS:-7}"
last=""
while true; do
  today="$(date +%F)"
  if [ "$(date +%H)" = "02" ] && [ "$last" != "$today" ]; then
    pg_dump -Fc > "/backups/guests-${today}.dump.tmp" && mv "/backups/guests-${today}.dump.tmp" "/backups/guests-${today}.dump"
    find /backups -name 'guests-*.dump' -mtime +"$KEEP_DAYS" -exec rm -f {} \;
    last="$today"
  fi
  sleep 300
done
