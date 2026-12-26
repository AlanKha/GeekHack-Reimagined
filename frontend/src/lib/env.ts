/** Read at request time, so one build works in every environment. */
export const env = {
  get apiUrl() {
    return (process.env.API_URL || 'http://localhost:8080').replace(/\/+$/, '');
  },
  get siteUrl() {
    return (process.env.SITE_URL || 'http://localhost:3000').replace(/\/+$/, '');
  },
  get isHttps() {
    return this.siteUrl.startsWith('https://');
  },
  get proxySecret() {
    return process.env.PROXY_SECRET || '';
  },
  /** How many reverse proxies in front of this server append to X-Forwarded-For. */
  get trustedProxyHops() {
    return Number.parseInt(process.env.TRUSTED_PROXY_HOPS || '0', 10) || 0;
  },
};
