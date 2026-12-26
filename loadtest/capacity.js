// Open-model read mix: RATE page views/s, each from a random one of CLIENTS addresses.
import http from 'k6/http'
import exec from 'k6/execution'
import { check, fail } from 'k6'
import { Counter } from 'k6/metrics'

const API = __ENV.API_URL || 'http://127.0.0.1:8097'
const SECRET = __ENV.PROXY_SECRET || 'load'
const RATE = Number(__ENV.RATE || 700), DURATION = __ENV.DURATION || '60s', WARMUP = __ENV.WARMUP || '10s'
const CLIENTS = Number(__ENV.CLIENTS || 20000)
const CACHED = __ENV.CACHED !== '0' // 0: leave out the two endpoints the app caches
const rnd = (n) => Math.floor(Math.random() * n)
const pick = (l) => l[rnd(l.length)]
const measured = new Counter('measured_requests')
const errors = new Counter('measured_errors')

const WORDS = `switch board keycaps case plate sound lube build typing layout stock desk spring foam pcb cable
stabilizer housing stem profile brass aluminum polycarbonate tactile linear clicky silent alps topre soldering
hotswap firmware layer thumb split ergonomic numpad spacebar legends blanks doubleshot dyesub resin artisan weight
gasket mount tray bottom films grease krytox dampening rattle hollow thocky clack scratchy smooth bump travel
actuation preload leaf click bar buckling membrane vintage retrobright yellowing restoration terminal trackpoint
knob encoder oled diode wire clip shipping customs sample prototype render vendor proxy invoice delay desoldering
anodizing polish walnut maple oak acrylic nylon capacitive magnetic trigger polling latency bootloader`.split(/\s+/)
// Phrases of common words, the most expensive searches there are.
const PHRASES = ['switch keycaps', 'really the board', 'board that sounds really', 'keycaps case', 'plate sound']
const term = () => {
  const x = Math.random()
  if (x < 0.4) return pick(WORDS)
  if (x < 0.85) return `${pick(WORDS)} ${pick(WORDS)}`
  return `gb${rnd(20000)}`
}

export function visitor(n, net = 10) {
  return { 'X-Client-IP': `${net}.${(n >> 16) & 255}.${(n >> 8) & 255}.${n & 255}`, 'X-Proxy-Secret': SECRET }
}
export function call(method, path, name, headers, body, want = 200) {
  const phase = exec.scenario.name === 'warmup' ? 'warmup' : exec.instance.currentTestRunDuration / 1000 < parseFloat(WARMUP) ? 'warmup' : 'steady'
  const res = http.request(method, API + path, body ? JSON.stringify(body) : null, { headers, tags: { name, phase } })
  if (phase === 'steady') {
    measured.add(1)
    if (res.status !== want) errors.add(1, { status: String(res.status), name })
  }
  check(res, { expected: (r) => r.status === want })
  return res
}

const WRITES = __ENV.WRITES ? ['reply', 'react', 'edit', 'delete', 'create_thread', 'view'] : []
const get = (path, name, headers) => call('GET', path, name, headers)

const steady = { executor: 'constant-arrival-rate', timeUnit: '1s', gracefulStop: '15s' }
const vus = Math.min(4000, Math.max(100, RATE))
export const scenarios = {
  warmup: { ...steady, rate: Math.ceil(RATE / 2), duration: WARMUP, preAllocatedVUs: Math.ceil(vus / 2), maxVUs: vus, exec: 'view', gracefulStop: '0s' },
  steady: { ...steady, rate: RATE, duration: DURATION, startTime: WARMUP, preAllocatedVUs: vus, maxVUs: vus, exec: 'view' },
}
export const NAMES = ['categories', 'stats', 'latest', 'category', 'category_threads', 'thread', 'posts', 'threads_deep', 'posts_deep', 'search', 'search_category', 'search_phrase_cat']
export const thresholds = {
  'http_req_duration{phase:steady}': ['p(95)<100'],
  'http_req_failed{phase:steady}': ['rate<0.001'],
  'dropped_iterations{scenario:steady}': ['count<1'],
}
// Naming a sub-metric in a threshold is how k6 is told to report it.
for (const n of [...NAMES, ...WRITES]) thresholds[`http_req_duration{phase:steady,name:${n}}`] = ['p(95)<100000']
for (const s of [0, 400, 401, 404, 429, 500, 503]) thresholds[`measured_errors{status:${s}}`] = ['count<1000000000']
export const options = {
  scenarios, thresholds, setupTimeout: '2m', discardResponseBodies: false,
  summaryTrendStats: ['p(50)', 'p(95)', 'p(99)', 'max', 'count'],
}

export function setup() {
  const h = visitor(1, 172)
  const j = (p) => http.get(API + p, { headers: h }).json()
  const stats = j('/api/stats')
  const newest = j('/api/threads?sort=new&per_page=1').data[0].id
  if (!(stats.posts > 900000)) fail(`not the bench dataset: ${JSON.stringify(stats)}`)
  const giant = j('/api/threads/1')
  return { threads: stats.threads, maxID: __ENV.MAX_ID ? Number(__ENV.MAX_ID) : 50000, newest, giantPages: Math.ceil(giant.post_count / 20), categories: j('/api/categories').data.map((c) => c.slug) }
}

export function view(d) {
  const h = visitor(rnd(CLIENTS))
  const x = Math.random()
  if (x < 0.25) { // home
    if (CACHED) { get('/api/categories', 'categories', h); get('/api/stats', 'stats', h) }
    get('/api/threads', 'latest', h)
  } else if (x < 0.5) { // category
    const slug = pick(d.categories)
    get(`/api/categories/${slug}`, 'category', h)
    get(`/api/threads?category=${slug}&sort=${pick(['active', 'active', 'new', 'top'])}&page=${1 + rnd(20)}`, 'category_threads', h)
  } else if (x < 0.85) { // any thread, any page of it
    const id = 1 + rnd(d.maxID)
    const t = get(`/api/threads/${id}`, 'thread', h)
    const pages = t.status === 200 ? Math.ceil(t.json('post_count') / 20) : 1
    get(`/api/threads/${id}/posts?page=${1 + rnd(pages)}`, 'posts', h)
    if (WRITES.length) call('POST', `/api/threads/${id}/view`, 'view', h, null, 204)
  } else if (x < 0.875) { // deep in the list of all threads
    get(`/api/threads?page=${1 + rnd(Math.floor(d.threads / 20))}`, 'threads_deep', h)
  } else if (x < 0.9) { // deep in the 100,000-post thread
    get(`/api/threads/1/posts?page=${1 + rnd(d.giantPages)}`, 'posts_deep', h)
  } else {
    const x = Math.random()
    if (x < 0.75) get(`/api/search?q=${encodeURIComponent(term())}`, 'search', h)
    else if (x < 0.9) get(`/api/search?q=${encodeURIComponent(term())}&category=${pick(d.categories)}`, 'search_category', h)
    else get(`/api/search?q=${encodeURIComponent(`"${pick(PHRASES)}"`)}&category=${pick(d.categories)}`, 'search_phrase_cat', h)
  }
}

const ms = (v) => v === undefined ? '-' : v.toFixed(2)
export function handleSummary(data) {
  const m = data.metrics, secs = parseFloat(DURATION) * (DURATION.endsWith('m') ? 60 : 1)
  const n = m.measured_requests ? m.measured_requests.values.count : 0
  const row = (k) => { const x = m[k]; return x && x.values.count ? x.values : null }
  const all = row('http_req_duration{phase:steady}') || {}
  let cached = 0
  const out = [`target ${RATE} views/s for ${DURATION}: ${(n / secs).toFixed(0)} req/s, p50 ${ms(all['p(50)'])} p95 ${ms(all['p(95)'])} p99 ${ms(all['p(99)'])} max ${ms(all.max)} ms`]
  const st = Object.entries(m).filter(([k, v]) => /^measured_errors{/.test(k) && v.values.count).map(([k, v]) => `${k.match(/status:(\d+)/)[1]}x${v.values.count}`)
  const drop = (m['dropped_iterations{scenario:steady}'] || { values: { count: 0 } }).values.count
  const lines = []
  for (const [k, v] of Object.entries(m)) {
    const g = k.match(/^http_req_duration{phase:steady,name:(.*)}$/)
    if (!g || !v.values.count) continue
    if (g[1] === 'categories' || g[1] === 'stats') cached += v.values.count
    lines.push(`  ${g[1].padEnd(17)} ${(v.values.count / secs).toFixed(0).padStart(6)}/s  p50 ${ms(v.values['p(50)']).padStart(7)}  p95 ${ms(v.values['p(95)']).padStart(7)}  p99 ${ms(v.values['p(99)']).padStart(7)}`)
  }
  out.push(`uncached ${((n - cached) / secs).toFixed(0)} req/s; errors ${st.join(' ') || 0}; dropped views ${drop}`)
  const ok = all['p(95)'] < 100 && !drop && (m.measured_errors ? m.measured_errors.values.count : 0) / n < 0.001
  out.push(ok ? 'PASS' : 'FAIL')
  const text = out.concat(lines).join('\n') + '\n'
  const files = { stdout: text }
  if (__ENV.OUT) files[__ENV.OUT] = JSON.stringify(data)
  return files
}
