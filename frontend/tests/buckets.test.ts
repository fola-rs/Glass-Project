// Run with:  npm test   (from the frontend folder)
// Node's built-in test runner, so there's nothing extra to install.
import { test } from 'node:test'
import assert from 'node:assert/strict'

import { buckets, headline } from '../src/lib/buckets.ts'

test('headline lists the counts in screen order', () => {
  assert.equal(
    headline({ waiting: 1, network: 2, laptop: 3, internet: 5 }),
    '5 to the internet · 3 on this laptop · 2 on your local network · 1 waiting',
  )
})

test('headline leaves out empty buckets', () => {
  assert.equal(headline({ internet: 0, laptop: 3, network: 0, waiting: 0 }), '3 on this laptop')
})

// The keys must match the Bucket constants in internal/apps/bucket.go.
test('there is one description for each of the four buckets', () => {
  assert.deepEqual(
    buckets.map((b) => b.key),
    ['internet', 'laptop', 'network', 'waiting'],
  )
})
