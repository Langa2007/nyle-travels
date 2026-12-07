import test from 'node:test'
import assert from 'node:assert/strict'
import { getAdminEndpoint, unwrapAdminRows } from '../app/utils/admin-page-data.js'

test('admin collections unwrap the Go API response envelopes', () => {
  assert.deepEqual(unwrapAdminRows('users', { status: 'success', data: { users: [{ id: 'u1' }] } }), [{ id: 'u1' }])
  assert.deepEqual(unwrapAdminRows('bookings', { data: { bookings: [{ id: 'b1' }] } }), [{ id: 'b1' }])
  assert.deepEqual(unwrapAdminRows('tours', { success: true, data: [{ id: 't1' }] }), [{ id: 't1' }])
})

test('admin API mapping targets supported Go resources', () => {
  assert.equal(getAdminEndpoint('travel-funds'), '/admin/travel-funds')
  assert.equal(getAdminEndpoint('custom-journeys'), '/admin/contacts')
  assert.equal(getAdminEndpoint('contact'), '/admin/contact')
  assert.equal(getAdminEndpoint('safaris'), '/tours')
  assert.equal(getAdminEndpoint('audit-logs'), '')
  assert.deepEqual(unwrapAdminRows('travel-funds', { data: { funds: [{ id: 'f1' }] } }), [{ id: 'f1' }])
})
