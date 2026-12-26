#!/usr/bin/env bash
# A production build of the site on :3090 and the API on :8090, with a fresh demo
# database. Used by Playwright and Lighthouse; ports differ from `make dev`.
set -euo pipefail
cd "$(dirname "$0")/../.."

export NODE_ENV=production NEXT_TELEMETRY_DISABLED=1
export PROXY_SECRET=local-stack TRUSTED_PROXY_HOPS=1
export API_URL=http://localhost:8090 SITE_URL=http://localhost:3090

work=$PWD/backend/.devdb/stack
rm -rf "$work"
mkdir -p "$work"
(cd backend && go build -o "$work/api" ./cmd/dev)

trap 'kill $(jobs -p) 2>/dev/null; wait' EXIT
trap 'exit 0' INT TERM
(cd "$work" && PORT=8090 LOG_LEVEL=warn exec ./api) &
api=$!
until curl --fail --silent --output /dev/null "$API_URL/healthz"; do
  kill -0 "$api" 2>/dev/null || { echo "The API did not start" >&2; exit 1; }
  sleep 1
done

cd frontend
npm run build
[ ! -d public ] || cp -R public .next/standalone/
cp -R .next/static .next/standalone/.next/
PORT=3090 HOSTNAME=localhost node .next/standalone/server.js &
wait
