const collectionKeys = {
  users: 'users',
  bookings: 'bookings',
  contacts: 'contacts',
  contact: 'contacts',
  inquiries: 'contacts',
  'custom-journeys': 'contacts',
  subscribers: 'subscribers',
  payments: 'payments',
  'travel-funds': 'funds',
  reports: 'reports',
  destinations: 'destinations',
  hotels: 'hotels',
  tours: 'tours',
  safaris: 'tours',
}

export function unwrapAdminRows(section, response) {
  const data = response?.data ?? response
  const key = collectionKeys[section]
  if (Array.isArray(data)) return data
  if (key && Array.isArray(data?.[key])) return data[key]
  if (Array.isArray(data?.items)) return data.items
  if (Array.isArray(data?.results)) return data.results
  return []
}

export function getAdminEndpoint(section) {
  return {
    analytics: '/admin/analytics',
    users: '/admin/users',
    bookings: '/admin/bookings',
    contacts: '/admin/contacts',
    contact: '/admin/contact',
    inquiries: '/admin/contacts',
    'custom-journeys': '/admin/contacts',
    subscribers: '/newsletter/admin/subscribers',
    payments: '/admin/payments',
    'travel-funds': '/admin/travel-funds',
    reports: '/admin/reports/user',
    tours: '/tours',
    safaris: '/tours',
    hotels: '/hotels',
    destinations: '/destinations',
  }[section] || ''
}
