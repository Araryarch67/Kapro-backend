// Uji beban katalog T4: k6 run --vus 20 --duration 60s --summary-export loadtest/results/katalog.json loadtest/katalog.js
// Variabel: BASE_URL (bawaan http://127.0.0.1:8105 — pakai 127.0.0.1, bukan localhost, agar tidak tertunda IPv6),
//           USERNAME / PASSWORD (bawaan akun mahasiswa seed).
import http from 'k6/http';
import { check } from 'k6';

const BASE = __ENV.BASE_URL || 'http://127.0.0.1:8105';

export const options = {
  thresholds: {
    http_req_failed: ['rate==0'],
    'http_req_duration{name:katalog}': ['p(95)<200'],
  },
};

export function setup() {
  const res = http.post(`${BASE}/api/v1/auth/login`,
    JSON.stringify({ username: __ENV.USERNAME || '5099000001', password: __ENV.PASSWORD || 'rahasia123' }),
    { headers: { 'Content-Type': 'application/json' } });
  check(res, { 'login 200': (r) => r.status === 200 });
  const token = res.json('data.token');
  // ambil cursor halaman dalam (± halaman 40 dengan limit 25) untuk campuran beban
  let cursor = '';
  for (let i = 0; i < 40; i++) {
    const page = http.get(`${BASE}/api/v1/proyek?limit=25${cursor ? `&cursor=${cursor}` : ''}`, { headers: { Authorization: `Bearer ${token}` } });
    const next = page.json('meta.pagination.next_cursor');
    if (!next) break;
    cursor = next;
  }
  return { token, deepCursor: cursor };
}

const QUERIES = [
  'limit=20',
  'teknologi=go&limit=20',
  'teknologi=react,python&limit=20',
  'q=antrean&limit=20',
  'q=kasir&teknologi=flutter&urut=judul&limit=20',
  'urut=sisa_kuota&limit=50',
];

export default function (data) {
  const qs = Math.random() < 0.2 && data.deepCursor
    ? `limit=25&cursor=${data.deepCursor}`
    : QUERIES[Math.floor(Math.random() * QUERIES.length)];
  const res = http.get(`${BASE}/api/v1/proyek?${qs}`, {
    headers: { Authorization: `Bearer ${data.token}` },
    tags: { name: 'katalog' },
  });
  check(res, {
    'status 200': (r) => r.status === 200,
    'maks. 2 query': (r) => Number(r.headers['X-Query-Count']) <= 2,
  });
}
