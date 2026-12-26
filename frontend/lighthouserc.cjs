// Lighthouse is an automated lab audit (a simulated mid-range phone), not a certification.
// Every limit is an error, checked against the median of the runs rather than the best one.
// `npx @lhci/cli autorun` builds and starts its own stack; set E2E_BASE_URL to audit a running one.
const running = process.env.E2E_BASE_URL;
const site = running || 'http://localhost:3090';

const limits = (assertions) =>
  Object.fromEntries(
    Object.entries(assertions).map(([id, limit]) => [id, ['error', { ...limit, aggregationMethod: 'median' }]]),
  );

module.exports = {
  ci: {
    collect: {
      url: ['/', '/c/keyboards', '/t/1', '/login'].map((path) => site + path),
      numberOfRuns: 3,
      ...(!running && {
        startServerCommand: './e2e/stack.sh',
        startServerReadyPattern: 'Ready in',
        startServerReadyTimeout: 300_000,
      }),
    },
    assert: {
      assertMatrix: [
        {
          matchingUrlPattern: '.*',
          assertions: limits({
            'categories:performance': { minScore: 0.95 },
            'categories:accessibility': { minScore: 1 },
            'categories:best-practices': { minScore: 1 },
            'largest-contentful-paint': { maxNumericValue: 2500 },
            'cumulative-layout-shift': { maxNumericValue: 0.05 },
            'total-blocking-time': { maxNumericValue: 200 },
            'resource-summary:script:size': { maxNumericValue: 200 * 1024 },
          }),
        },
        {
          // The log in page asks not to be indexed, which the SEO audit counts against it.
          matchingUrlPattern: '^(?!.*/login$).*$',
          assertions: limits({ 'categories:seo': { minScore: 1 } }),
        },
      ],
    },
    upload: { target: 'filesystem', outputDir: '.lighthouseci/reports' },
  },
};
