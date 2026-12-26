import http from 'k6/http'
import exec from 'k6/execution'
import { check, fail, sleep } from 'k6'

const API = (__ENV.API_URL || 'http://localhost:8080').replace(/\/$/, '')
const PROXY_SECRET = __ENV.PROXY_SECRET || ''
export const RATE = Number(__ENV.RATE || 20) // visits started per second
export const DURATION = __ENV.DURATION || '1m'

const SEARCHES = ['switch', 'keycap', 'lube', 'stabilizer', 'build log', 'group buy', 'tactile', 'keyboard']

export const pick = (list) => list[Math.floor(Math.random() * list.length)]
export const think = (max = 2) => sleep(0.2 + Math.random() * max)

/** One simulated person: a stable private address, trusted because we know the proxy secret. */
export function visitor(n = exec.scenario.iterationInTest, net = 10) {
  return { 'X-Client-IP': `${net}.${(n >> 16) & 255}.${(n >> 8) & 255}.${n & 255}`, 'X-Proxy-Secret': PROXY_SECRET }
}

export function call(method, path, name, { headers, body, expected = 200, token } = {}) {
  const res = http.request(method, API + path, body ? JSON.stringify(body) : null, {
    headers: {
      ...headers,
      ...(body && { 'Content-Type': 'application/json' }),
      ...(token && { Authorization: `Bearer ${token}` }),
    },
    tags: { name },
    responseCallback: http.expectedStatuses(expected),
  })
  check(res, { 'expected status': (r) => r.status === expected }, { name })
  return res
}

/** Finds real categories, threads and long threads so the scripts hold no hard-coded ids. */
export function discover() {
  if (!PROXY_SECRET) fail('Set PROXY_SECRET to the value the API was started with, or every visitor shares one rate limit.')
  const headers = visitor(0, 172)
  const categories = call('GET', '/api/categories', 'setup', { headers }).json('data').map((c) => c.slug)
  const threads = []
  for (const slug of categories) {
    const page = call('GET', `/api/threads?category=${slug}&per_page=100`, 'setup', { headers }).json()
    threads.push(...page.data.map((t) => ({ id: t.id, pages: Math.ceil(t.post_count / 20) })))
  }
  if (!threads.length) fail('The database is empty. Start it with: cd backend && go run ./cmd/dev -bench')
  const byLength = [...threads].sort((a, b) => b.pages - a.pages)
  return { categories, threads, longest: byLength.slice(0, 20) }
}

const threadPage = (id, page, name, headers) => {
  call('GET', `/api/threads/${id}`, 'thread', { headers })
  call('GET', `/api/threads/${id}/posts?page=${page}`, name, { headers })
}

/** Home, a category, a thread, sometimes a deep page or a search: the calls the site makes for each. */
export function browse(data) {
  const headers = visitor()
  call('GET', '/api/categories', 'categories', { headers })
  call('GET', '/api/threads', 'latest', { headers })
  call('GET', '/api/stats', 'stats', { headers })
  think()

  const slug = pick(data.categories)
  call('GET', `/api/categories/${slug}`, 'category', { headers })
  call('GET', `/api/threads?category=${slug}&page=${1 + Math.floor(Math.random() * 3)}`, 'category_threads', { headers })
  think()

  const thread = pick(data.threads)
  threadPage(thread.id, 1, 'posts', headers)
  call('POST', `/api/threads/${thread.id}/view`, 'view', { headers, expected: 204 })
  think()

  if (Math.random() < 0.3) {
    const deep = pick(data.longest)
    threadPage(deep.id, deep.pages, 'posts_deep', headers)
    think()
  }
  if (Math.random() < 0.25) call('GET', `/api/search?q=${encodeURIComponent(pick(SEARCHES))}`, 'search', { headers })
}

/** Failures and dropped visits fail the run too: a fast answer to fewer people is not a pass. */
export const thresholds = {
  http_req_failed: ['rate<0.001'],
  checks: ['rate>0.999'],
  dropped_iterations: ['count<1'],
  'http_req_duration{name:latest}': ['p(95)<100'],
  'http_req_duration{name:categories}': ['p(95)<100'],
  'http_req_duration{name:category_threads}': ['p(95)<100'],
  'http_req_duration{name:thread}': ['p(95)<100'],
  'http_req_duration{name:posts}': ['p(95)<100'],
  'http_req_duration{name:posts_deep}': ['p(95)<100'],
  'http_req_duration{name:search}': ['p(95)<250'],
}

export const arrivals = (rate) => ({
  executor: 'ramping-arrival-rate',
  startRate: 1,
  timeUnit: '1s',
  preAllocatedVUs: Math.max(20, rate * 8),
  maxVUs: Math.max(50, rate * 20),
  stages: [
    { target: rate, duration: '15s' },
    { target: rate, duration: DURATION },
  ],
})
