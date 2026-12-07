import test from 'node:test'
import assert from 'node:assert/strict'
import { getGoApiOrigin } from '../server/utils/api-origin.mjs'

test('normalizes the private Go API origin without baking in a deployment URL', () => {
  assert.equal(getGoApiOrigin('  https://api.example.test/api/// '), 'https://api.example.test/api')
})

test('rejects a missing Go API origin', () => {
  assert.throws(() => getGoApiOrigin(''), /not configured/)
  assert.throws(() => getGoApiOrigin(undefined), /not configured/)
})
