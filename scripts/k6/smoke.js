import http from 'k6/http';
import { check } from 'k6';

// Sustained load on one public endpoint without client think-time.
// Run: TARGET=/health BASE_URL=http://127.0.0.1:3000 k6 run scripts/k6/smoke.js
export const options = {
  scenarios: {
    endpoint_load: {
      executor: 'constant-vus',
      vus: Number(__ENV.VUS || 20),
      duration: __ENV.DURATION || '15s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<500'],
  },
};

const BASE = __ENV.BASE_URL || 'http://127.0.0.1:3000';
const TARGETS = [
  '/health',
  '/',
  '/docs',
  '/docs/introduction',
  '/api/docs/introduction',
];
const TARGET = __ENV.TARGET || '/health';

if (!TARGETS.includes(TARGET)) {
  throw new Error(`Unsupported TARGET "${TARGET}". Choose one of: ${TARGETS.join(', ')}`);
}

export default function () {
  const res = http.get(`${BASE}${TARGET}`, { redirects: 0, tags: { name: TARGET } });
  check(res, {
    'expected status': (r) => (TARGET === '/docs' ? r.status === 302 : r.status === 200),
  });
}
