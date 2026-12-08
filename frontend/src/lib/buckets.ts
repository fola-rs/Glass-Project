// The words for the four buckets, in one place, so the legend and the cards
// always say the same thing. Go decides which bucket a connection is in
// (internal/apps/bucket.go); this file only describes them.

export type BucketKey = 'internet' | 'laptop' | 'network' | 'waiting'

export interface BucketInfo {
  key: BucketKey // the same text Go sends, and the name of its count field
  label: string // follows a number: "5 to the internet"
  note: string // "what does this mean?" in one line
  addresses: string // what the other end's address looks like
}

// The order here is the order on screen.
export const buckets: BucketInfo[] = [
  {
    key: 'internet',
    label: 'to the internet',
    note: 'The other end is a computer somewhere beyond your network.',
    addresses: 'any address not listed below, e.g. 142.250.1.1',
  },
  {
    key: 'laptop',
    label: 'on this laptop',
    note: 'Both ends are on this laptop, so nothing goes over Wi-Fi.',
    addresses: '127.x.x.x or ::1, or the same address at both ends',
  },
  {
    key: 'network',
    label: 'on your local network',
    note: 'The other end is nearby on your home or uni network, such as your router.',
    addresses: '10.x, 172.16–31.x, 192.168.x, 169.254.x, or IPv6 starting fc, fd or fe80',
  },
  {
    key: 'waiting',
    label: 'waiting',
    note: 'No one on the other end yet: usually a program listening (LISTEN) for a connection.',
    addresses: '0.0.0.0 or ::',
  },
]

// headline turns the counts into the text after the app's name, for example
// "5 to the internet · 3 on this laptop". Buckets with nothing are left out.
export function headline(counts: Record<BucketKey, number>): string {
  return buckets
    .filter((b) => counts[b.key] > 0)
    .map((b) => `${counts[b.key]} ${b.label}`)
    .join(' · ')
}
