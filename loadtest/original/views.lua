-- The same page views against either API. orig needs 1.6 requests per view on average, new needs 2.
local orig = os.getenv("VERSION") == "orig"
local slugs = {}
for s in string.gmatch(os.getenv("SLUGS"), "%S+") do slugs[#slugs + 1] = s end
local id, queue = 0, {}
function setup(thread) id = id + 1; thread:set("seed", id * 7919 + os.time()) end
function init() math.randomseed(seed) end
local function r(n) return math.random(0, n - 1) end
local function add(path, h) queue[#queue + 1] = wrk.format("GET", path, h) end
function request()
  if #queue == 0 then
    local n = r(20000); local ip = "10.0." .. math.floor(n / 256) .. "." .. (n % 256)
    local h = orig and { ["X-Forwarded-For"] = ip } or { ["X-Client-IP"] = ip, ["X-Proxy-Secret"] = "load" }
    local x, c, page, t = math.random(), 1 + r(#slugs), 1 + r(20), 2 + r(49999)
    if x < 0.3 then add("/api/threads", h); add("/api/categories", h)
    elseif x < 0.6 then
      if orig then add("/api/threads?category_id=" .. c .. "&page=" .. page .. "&per_page=20", h); add("/api/categories/" .. c, h)
      else add("/api/threads?category=" .. slugs[c] .. "&page=" .. page, h); add("/api/categories/" .. slugs[c], h) end
    else
      if not orig then add("/api/threads/" .. t .. "/posts?page=1", h) end
      add("/api/threads/" .. t, h)
    end
  end
  return table.remove(queue)
end
function done(s, l, _)
  local rps = s.requests / (s.duration / 1e6)
  io.write(string.format("%s: %.0f page views/s (%.0f requests/s) p50 %.2f p95 %.2f p99 %.2f ms | non-200 %d timeouts %d errors %d\n", os.getenv("VERSION"),
    rps / (orig and 1.6 or 2), rps, l:percentile(50) / 1000, l:percentile(95) / 1000, l:percentile(99) / 1000, s.errors.status, s.errors.timeout, s.errors.connect + s.errors.read + s.errors.write))
end
