import { getRequestURL, getRouterParam, proxyRequest, setResponseHeaders } from 'h3'
import { getGoApiOrigin } from '../../utils/api-origin.mjs'

const hopByHopHeaders = new Set([
  'connection',
  'content-length',
  'host',
  'keep-alive',
  'proxy-authenticate',
  'proxy-authorization',
  'te',
  'trailer',
  'transfer-encoding',
  'upgrade',
  'content-encoding',
  'accept-encoding',
])

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)
  let origin
  try { origin = getGoApiOrigin(config.goApiBase) }
  catch { throw createError({ statusCode: 500, statusMessage: 'Go API origin is not configured.' }) }

  const path = getRouterParam(event, 'path') || ''
  const incoming = getRequestURL(event)
  const target = `${origin}/${path}${incoming.search}`
  const headers = new Headers(event.headers)
  for (const header of hopByHopHeaders) headers.delete(header)

  try {
    const response = await proxyRequest(event, target, {
      fetch: globalThis.fetch,
      headers,
      onResponse(_event, upstream) {
        const forwarded = new Headers(upstream.headers)
        for (const header of hopByHopHeaders) forwarded.delete(header)
        setResponseHeaders(event, Object.fromEntries(forwarded.entries()))
      },
    })
    return response
  } catch (error) {
    if (error && typeof error === 'object' && 'statusCode' in error) throw error
    throw createError({
      statusCode: 502,
      statusMessage: 'Failed to reach the Go API.',
    })
  }
})
