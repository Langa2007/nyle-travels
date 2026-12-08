import test from 'node:test'
import assert from 'node:assert/strict'
import { catalogRows, mergeCatalogImages } from '../app/utils/catalog-data.js'

test('reads catalog arrays from the API data envelope', () => {
  const rows = [{ slug: 'diani-beach' }]
  assert.deepEqual(catalogRows({ status: 'success', data: { destinations: rows } }, 'destinations'), rows)
  assert.deepEqual(catalogRows({ data: { data: { hotels: rows } } }, 'hotels'), rows)
  assert.deepEqual(catalogRows(rows, 'destinations'), rows)
})

test('fills missing catalog images using matching curated entries', () => {
  const rows = [
    { name: 'Hell’s Gate', slug: 'hells-gate', featured_image: null },
    { name: 'Lamu', slug: 'lamu', featured_image: null },
    { name: 'Diani Beach', slug: 'diani-beach', featured_image: 'existing.jpg' },
  ]
  const sources = [
    { name: "Hell's Gate National Park", slug: 'hells-gate-national-park', image: 'hells-gate.jpg' },
    { name: 'Lamu Island', slug: 'lamu-island', image: 'lamu.jpg' },
    { name: 'Diani Beach', slug: 'diani-beach', image: 'replacement.jpg' },
  ]

  assert.deepEqual(mergeCatalogImages(rows, sources), [
    { name: 'Hell’s Gate', slug: 'hells-gate', featured_image: 'hells-gate.jpg' },
    { name: 'Lamu', slug: 'lamu', featured_image: 'lamu.jpg' },
    { name: 'Diani Beach', slug: 'diani-beach', featured_image: 'existing.jpg' },
  ])
})
