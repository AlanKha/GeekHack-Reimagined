# Deploying

Two services: the Next.js site and the Go API. Only the site is called by browsers. The API still has a public
address, because the site reaches it over the internet, and it needs Postgres. Redis is optional.

Prices and limits below were read on the providers' own pages on 25 December 2026. Check them again before relying on them.
Nobody has run these steps end to end yet; correct this page when you do.

## Choosing hosts

| Part | Option | Cost | Catch |
| --- | --- | --- | --- |
| Site | [Vercel Hobby](https://vercel.com/docs/plans/hobby) | Free | Personal, non-commercial use only. See the CSP check below. |
| Site | `frontend/Dockerfile` on any container host | As for the API | Same process as in CI; you run it. |
| API | [Render free](https://render.com/docs/free) | Free | Sleeps after 15 idle minutes; waking takes about a minute. 750 hours a month. |
| API | [Render 0.5c-512mb](https://render.com/pricing) | $7/month | Always on. |
| API | [Fly.io](https://docs.fly.io/about/pricing) shared-cpu-1x, 256 MB | $2.19/month, within the $5 monthly allowance once a card is added | Always on if auto-stop is off. |
| Postgres | [Neon free](https://neon.com/pricing) | Free | 1 GB and 100 CU-hours per project. Suspends after 5 idle minutes, so the next query waits for it to resume. |
| Postgres | Render free | Free | Deleted after 30 days plus a 14-day grace period. Not suitable. |
| Redis | [Render Key Value free](https://render.com/docs/free) | Free | In memory only, which is fine: it holds cache and rate-limit counters. |
| Redis | [Upstash free](https://upstash.com/pricing/redis) | Free | 500,000 commands a month. Use it if the API is not on Render. |

Start with **Vercel + Render free + Neon** for no money and no card. The cost is cold starts: cached pages stay quick,
but the first login, search or uncached page after a quiet spell can wait a minute or time out. For a link on a
CV, pay for an always-on API. A scheduled ping also prevents sleep but uses up the free hours; ping `/healthz`,
which does not touch the database, not `/readyz`, which would keep Neon awake as well.

Put everything in one region (the examples use US East).

## Steps

### 1. Postgres (Neon)

Create a project with Postgres 16 in AWS US East. Copy the **direct** connection string, not the pooled one: migrations
take a session-level advisory lock, which a transaction pooler breaks. Keep `sslmode=require`.

### 2. API and Redis (Render)

1. Push the repository to GitHub. In Render choose **New > Blueprint** and pick it. Render reads [`render.yaml`](../render.yaml).
2. Paste the Neon string when it asks for `DATABASE_URL`. `PROXY_SECRET` and `METRICS_TOKEN` are generated.
3. The API migrates the database when it starts. Check `https://<api>.onrender.com/readyz` returns `{"status":"ready"}`.
4. Load the demo content once, from your machine:

   ```sh
   cd backend && DATABASE_URL='<neon string>' go run ./cmd/seed
   ```

   It refuses to touch a database that already has users. `-reset` deletes everything first.
5. Copy `PROXY_SECRET` from the service's **Environment** page for the next step.

`render.yaml` waits for CI to pass before it deploys a commit.

**Fly.io instead:** in `backend/`, run `fly launch --no-deploy --internal-port 8080 --vm-memory 256`, answer no to
Postgres and Redis, then `fly secrets set DATABASE_URL=... REDIS_URL=... PROXY_SECRET=$(openssl rand -hex 32) METRICS_TOKEN=$(openssl rand -hex 32)`.
In the generated `fly.toml` set `min_machines_running = 1`, `auto_stop_machines = "off"` and a health check on `/healthz`, then `fly deploy --ha=false`.

### 3. Site (Vercel)

1. **Add New > Project**, import the repository, set **Root Directory** to `frontend`. Next.js is detected; leave the build settings alone.
2. Set the function region to match the API (Washington, D.C., `iad1`).
3. Add the variables below for Production and deploy. Previews would use the same API and database, so leave them unset there or turn previews off.

| Site variable | Value |
| --- | --- |
| `API_URL` | `https://<api>.onrender.com`, no trailing slash |
| `PROXY_SECRET` | Exactly the API's value. If it differs, all visitors share one rate limit. |
| `SITE_URL` | The public `https://` address. Used for canonical links, and `https` turns on Secure cookies. |
| `TRUSTED_PROXY_HOPS` | `1` on Vercel. Elsewhere, the number of proxies that append to `X-Forwarded-For`. |

| API variable | Value |
| --- | --- |
| `DATABASE_URL` | Required |
| `REDIS_URL` | Optional; `rediss://` for TLS. Without it, limits and cache are per process. |
| `PROXY_SECRET` | Long and random |
| `METRICS_TOKEN` | Long and random. **If empty, `/metrics` is public.** |
| `LOG_LEVEL` | `info` |
| `PORT` | Set by the host; defaults to 8080 |

**Check this before trusting Vercel.** The site adds its Content-Security-Policy and reads the caller's address by hooking
Node's HTTP server when it starts (`frontend/src/server/http.ts`). CI tests that only on a plain Node server.
Vercel serves prerendered pages from its CDN without running that code, so they may arrive without the policy. This has
not been tested on Vercel. If the check below fails, host the site from `frontend/Dockerfile` instead (Render, Fly.io),
with the same variables and `SITE_URL` also passed as a build argument.

## Verify

```sh
SITE=https://your-site.example
API=https://your-api.example

curl -fsS $API/readyz
curl -s -o /dev/null -w '%{http_code}\n' $API/metrics        # 401
for path in / /login /t/1; do                                # a policy for every page, on repeat visits too
  curl -s -D - -o /dev/null $SITE$path | grep -i '^content-security-policy' || echo "MISSING on $path"
done
```

Then, in a browser: log in with the demo account, post, react and log out. In the API log, `client` should show your own
address for your login. If it shows a proxy or the same address for everyone, correct `TRUSTED_PROXY_HOPS`.

The end-to-end suite can run against a deployment with `E2E_BASE_URL=$SITE npx playwright test --workers=1`, but it
creates accounts and threads and will meet the real rate limits. Prefer a staging copy. Do not load test a free host.

## Evidence other people can check

Publish the link to a result, not only the number, and date it. Scores change.

| Check | What it is | How |
| --- | --- | --- |
| [PageSpeed Insights](https://pagespeed.web.dev/) | Google runs Lighthouse, an automated lab **audit**, from its own servers. It also shows real Chrome user data once a site has enough visitors; a new site will not. Not a certification. | Enter the URL. Lab scores vary, so run it several times, after waking the API. |
| [HTTP Observatory](https://developer.mozilla.org/en-US/observatory) | Mozilla's automated grade of security headers and cookies. Says nothing about application bugs. | Enter the domain. |
| [SSL Labs](https://www.ssllabs.com/ssltest/) | Qualys grades the TLS setup. On Vercel or Render that mostly grades the host. | Enter the domain; it can stay off the public boards. |
| [OpenSSF Scorecard](https://scorecard.dev/) | Automated checks of repository practice: pinned dependencies, token permissions, branch protection, code review. Not a code audit. A solo project loses points for review and contributors. | `scorecard.yml` publishes to `scorecard.dev/viewer/?uri=github.com/AlanKha/GeekHack-Reimagined` after the first run on `main`. |
| [OpenSSF Best Practices](https://www.bestpractices.dev/) | A **self-certified** questionnaire with public answers. | Sign in with GitHub, add the repository, answer truthfully with links. |
| [Go Report Card](https://goreportcard.com/) | Automated gofmt, vet and similar linters on the Go code. A low bar; CI here is stricter. | Enter `github.com/AlanKha/GeekHack-Reimagined/backend`. |
| [W3C Nu validator](https://validator.w3.org/nu/) | Checks that HTML follows the standard. Not an accessibility check. | Enter each kind of page: home, category, thread, login. |
| GitHub Actions | Tests, race detector, axe, Lighthouse budgets and CodeQL, with logs and reports attached to each run. | Link the workflow run. |

axe and Lighthouse find only some accessibility problems. A passing run supports "no violations found by axe", not "WCAG compliant".

Repository settings that these checks need are on GitHub: require the CI jobs on `main`, enable private vulnerability
reporting (Settings > Advanced Security), and enable Dependabot alerts.
