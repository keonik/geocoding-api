import type { Page } from '@playwright/test'

const dataset = (id: number, name: string, status: string) => ({
  id, name, state: 'OH', county: name.split(' ')[0], file_type: 'geojson', file_path: `/uploads/${id}.geojson`,
  file_size: 1_234_567 * id, record_count: 52_000 * id, status, uploaded_by: 1,
  uploaded_at: `2026-11-${10 + id}T15:04:05Z`, ...(status === 'failed' ? { error_message: 'bad geometry' } : {}),
})

const datasets = [
  dataset(1, 'Adams County', 'completed'),
  dataset(2, 'Brown County', 'failed'),
  dataset(3, 'Clark County', 'processing'),
  dataset(4, 'Darke County', 'pending'),
]

const routes: Record<string, (url: URL) => unknown> = {
  '/api/v1/admin/stats': () => ({ total_users: 42, active_keys: 17, calls_today: 1234, zip_codes: 33_791 }),
  '/api/v1/admin/users': () => [
    { id: 1, email: 'admin@example.com', name: 'Admin', plan_type: 'enterprise', is_active: true, is_admin: true, created_at: '2026-01-02T00:00:00Z', monthly_usage: 900, today_usage: 30, total_usage: 12_000, active_keys: 2 },
    { id: 2, email: 'user@example.com', name: 'User', plan_type: 'free', is_active: false, is_admin: false, created_at: '2026-03-04T00:00:00Z', monthly_usage: 12, today_usage: 0, total_usage: 50, active_keys: 1 },
  ],
  '/api/v1/admin/api-keys': () => [
    { id: 1, user_email: 'admin@example.com', name: 'prod', key_preview: 'geo_abcd…', is_active: true, created_at: '2026-01-02T00:00:00Z', last_used_at: '2026-11-30T12:00:00Z' },
  ],
  '/api/v1/admin/analytics': () => ({
    total_calls: 5000, billable_calls: 4200, success_count: 4750, error_count: 250, avg_response_time: 42.5,
    endpoints: [
      { endpoint: '/api/v1/geocode', total: 2400, billable: 2200, avg_time: 30 },
      { endpoint: '/api/v1/reverse', total: 1500, billable: 1300, avg_time: 55 },
      { endpoint: '/api/v1/search', total: 1100, billable: 700, avg_time: 48 },
    ],
    daily_usage: [
      { date: '2026-11-27', total_calls: 800, billable_calls: 650 },
      { date: '2026-11-28', total_calls: 950, billable_calls: 800 },
      { date: '2026-11-29', total_calls: 1200, billable_calls: 1000 },
      { date: '2026-11-30', total_calls: 1050, billable_calls: 900 },
      { date: '2026-12-01', total_calls: 1000, billable_calls: 850 },
    ],
  }),
  '/api/v1/admin/datasets/2/reprocess': () => null,
  '/api/v1/admin/users/1/status': () => null,
  '/api/v1/admin/datasets': (url) => {
    const status = url.searchParams.get('status')
    const list = status ? datasets.filter((d) => d.status === status) : datasets
    return { datasets: list, total: list.length, limit: 50, offset: 0 }
  },
  '/api/v1/user/api-keys': () => ({
    api_keys: [{ id: '1', user_id: 1, name: 'prod', key_preview: 'geo_abcd…', permissions: ['geocode', 'search'], created_at: '2026-01-02T00:00:00Z', last_used_at: '2026-11-30T12:00:00Z' }],
    count: 1,
  }),
  '/api/v1/user/usage': () => ({
    usage_summary: { user_id: 1, month: '2026-12', total_calls: 1234, billable_calls: 1000, total_cost: 0, endpoint_breakdown: { '/api/v1/geocode': 800, '/api/v1/search': 434 } },
    rate_limit: { within_limit: true, current_usage: 1234, monthly_limit: 10_000, remaining: 8766 },
  }),
  '/api/v1/user/usage/daily': () =>
    ['2026-11-30', '2026-11-29', '2026-11-28', '2026-11-27'].map((date, i) => ({ date, total_calls: 300 - 40 * i, billable_calls: 250 - 30 * i, unique_endpoints: 3 })),
  '/api/v1/user/usage/endpoints': () => [
    { endpoint: '/api/v1/geocode', total_calls: 800, billable_calls: 700, avg_response_time: 31, success_count: 790, error_count: 10 },
    { endpoint: '/api/v1/search', total_calls: 434, billable_calls: 300, avg_response_time: 48, success_count: 430, error_count: 4 },
  ],
  '/api/v1/user/usage/keys': () => [
    { key_id: 1, name: 'prod', key_preview: 'geo_abcd…', is_active: true, total_calls: 1234, billable_calls: 1000, avg_response_time: 36, error_count: 14, last_call: '2026-11-30T12:00:00Z' },
  ],
  '/api/v1/admin/datasets/stats': () => ({
    total_datasets: 4, total_records: 520_000, state_breakdown: { OH: 4 },
    status_breakdown: { completed: 1, failed: 1, processing: 1, pending: 1 }, total_storage_size: 7_407_402,
  }),
}

export async function signInAsAdmin(page: Page) {
  await page.addInitScript(() => {
    localStorage.setItem('authToken', 'test-token')
    localStorage.setItem('user', JSON.stringify({ id: 1, email: 'admin@example.com', name: 'Admin', is_admin: true, plan_type: 'enterprise' }))
  })
}

export async function mockAPI(page: Page) {
  // External fonts load or fail depending on the network, which changes text rendering.
  await page.route(/^https?:\/\/(?!127\.0\.0\.1[:/])/, (route) => route.abort())
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    const handler = routes[url.pathname]
    if (!handler) return route.fulfill({ status: 404, json: { success: false, error: 'not mocked' } })
    await route.fulfill({ json: { success: true, data: handler(url) } })
  })
}
