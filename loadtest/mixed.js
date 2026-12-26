// Readers plus signed-in members who post, reply, edit and react.
// This writes to the database: use a throwaway one.
import exec from 'k6/execution'
import { arrivals, browse, call, discover, pick, RATE, think, thresholds, visitor } from './lib.js'

const MEMBERS = Number(__ENV.MEMBERS || 60)

export const options = {
  setupTimeout: '3m',
  scenarios: {
    readers: { ...arrivals(RATE), exec: 'read' },
    // Every member writes at a human pace, so per-account limits stay on.
    members: { executor: 'constant-vus', vus: MEMBERS, duration: __ENV.DURATION || '1m', exec: 'write' },
  },
  thresholds: {
    ...thresholds,
    'http_req_duration{name:create_thread}': ['p(95)<200'],
    'http_req_duration{name:reply}': ['p(95)<200'],
    'http_req_duration{name:edit}': ['p(95)<200'],
    'http_req_duration{name:react}': ['p(95)<200'],
  },
}

export function setup() {
  const data = discover()
  const run = Date.now().toString(36)
  data.members = Array.from({ length: MEMBERS }, (_, i) => {
    const username = `load_${run}_${i}`
    const headers = visitor(i + 1, 172)
    const body = { username, email: `${username}@example.com`, password: 'load-test-only-password' }
    return { headers, token: call('POST', '/api/auth/register', 'register', { headers, body, expected: 201 }).json('token') }
  })
  return data
}

export const read = browse

export function write(data) {
  const { headers, token } = data.members[(exec.vu.idInTest - 1) % data.members.length]
  think(10)
  const own = call('POST', '/api/threads', 'create_thread', {
    headers, token, expected: 201,
    body: { category_slug: pick(data.categories), title: `Load test thread ${exec.scenario.iterationInTest}`, content: 'Written by loadtest/mixed.js.' },
  }).json()
  think(10)
  // Half the replies land on one thread at once, which exercises post numbering under contention.
  const target = Math.random() < 0.5 ? data.threads[0].id : own.id
  const reply = call('POST', `/api/threads/${target}/posts`, 'reply', {
    headers, token, expected: 201, body: { content: 'A reply with **markdown** and a [link](https://example.com).' },
  }).json()
  think(10)
  call('PATCH', `/api/posts/${reply.id}`, 'edit', { headers, token, body: { content: 'An edited reply.' } })
  call('PUT', `/api/posts/${reply.id}/reaction`, 'react', { headers, token, body: { type: 'thock' } })
  call('GET', `/api/threads/${target}/my-reactions`, 'my_reactions', { headers, token })
  think(20)
}
