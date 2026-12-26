#!/bin/bash
# The API and Postgres in containers with CPU and memory limits, holding 1,000,000 posts, and k6 in a third
# container without limits.
#   colima start -p ghbench --runtime containerd --cpu 7 --memory 6
#   loadtest/capped.sh up          build, start and fill
#   loadtest/capped.sh run 700 60  700 page views/s for 60 s
# Set CTR to use another Docker-compatible CLI, for example CTR=docker.
set -euo pipefail
cd "$(dirname "$0")/.."
CTR=${CTR:-colima -p ghbench nerdctl --}
DB='postgres://geekhack:local-only@pg:5432/geekhack?sslmode=disable'

case ${1:-} in
up)
  $CTR network create gh
  $CTR build -t geekhack-api backend
  $CTR run -d --name pg --network gh --cpus 2 --memory 2g --memory-swap 2g --shm-size 256m \
    -e POSTGRES_USER=geekhack -e POSTGRES_PASSWORD=local-only -e POSTGRES_DB=geekhack postgres:16-alpine \
    -c shared_buffers=512MB -c effective_cache_size=1536MB
  until $CTR exec pg pg_isready -h 127.0.0.1 -U geekhack >/dev/null 2>&1; do sleep 1; done
  $CTR run --rm --network gh -e DATABASE_URL="$DB" geekhack-api /seed -scale bench
  $CTR exec pg psql -U geekhack -c 'vacuum analyze'
  $CTR run -d --name api --network gh --cpus 1 --memory 512m --memory-swap 512m \
    -e DATABASE_URL="$DB" -e PROXY_SECRET=load geekhack-api
  ;;
run)
  $CTR run --rm -i --network gh -e API_URL=http://api:8080 -e PROXY_SECRET=load \
    -e RATE="${2:-700}" -e DURATION="${3:-60}s" grafana/k6:2.4.0 run --quiet --no-usage-report - <loadtest/capacity.js
  ;;
*)
  echo "usage: $0 up | run [page views per second] [seconds]" >&2
  exit 2
  ;;
esac
