export function getGoApiOrigin(value) {
  const origin = String(value || '').trim().replace(/\/+$/, '')
  if (!origin) throw new Error('Go API origin is not configured.')
  return origin
}
