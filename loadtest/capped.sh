#!/bin/bash
# Starts the API and Postgres in containers with CPU and memory limits, loads 1,000,000 posts and
# leaves both running for capacity.js. Set CTR to another Docker-compatible CLI, for example CTR=docker.
#   colima start -p ghbench --runtime containerd --cpu 4 --memory 5
set -euo pipefail
cd "$(dirname "$0")/.."
CTR=${CTR:-colima -p ghbench nerdctl --}
DB='postgres://geekhack:local-only@pg:5432/geekhack?sslmode=disable'

$CTR network create gh
$CTR build -t geekhack-api backend
$CTR run -d --name pg --network gh --cpus 2 --memory 2g --memory-swap 2g --shm-size 256m \
  -e POSTGRES_USER=geekhack -e POSTGRES_PASSWORD=local-only -e POSTGRES_DB=geekhack postgres:16-alpine \
  -c shared_buffers=512MB -c effective_cache_size=1536MB
until $CTR exec pg pg_isready -h 127.0.0.1 -U geekhack >/dev/null 2>&1; do sleep 1; done
$CTR run --rm --network gh -e DATABASE_URL="$DB" geekhack-api /seed -scale bench
$CTR exec pg psql -U geekhack -c 'vacuum analyze'
$CTR run -d --name api --network gh --cpus 1 --memory 512m --memory-swap 512m -p 127.0.0.1:8097:8080 \
  -e DATABASE_URL="$DB" -e PROXY_SECRET=load geekhack-api
