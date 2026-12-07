import { deleteCookie, getCookie, getRequestHeaders, getRequestURL, setCookie } from 'h3'

const hopByHopHeaders = new Set([
  'connection', 'content-length', 'host', 'keep-alive', 'proxy-authenticate',
  'proxy-authorization', 'te', 'trailer', 'transfer-encoding', 'upgrade',
  'content-encoding', 'accept-encoding', 'cookie',
])

function filteredHeaders(source) {
  const headers = new Headers()
  source.forEach((value, key) => {
    if (!hopByHopHeaders.has(key.toLowerCase())) headers.set(key, value)
  })
  return headers
}

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)
  const target = String(config.goApiBase || '').trim().replace(/\/+$/, '')
  if (!target) {
    throw createError({ statusCode: 503, statusMessage: 'Set NUXT_GO_API_BASE to the Go API base URL ending in /api.' })
  }

  const path = event.context.params?.path || ''
  const incoming = getRequestURL(event)
  const upstreamUrl = `${target}/${path}${incoming.search}`
  const method = event.method.toUpperCase()
  const requestHeaders = getRequestHeaders(event)
  const headers = filteredHeaders(new Headers(requestHeaders))
  const cookieToken = getCookie(event, 'nyle_admin_token')
  if (cookieToken && !requestHeaders.authorization) headers.set('authorization', `Bearer ${cookieToken}`)

  const body = ['GET', 'HEAD'].includes(method) ? undefined : await readRawBody(event, false)
  try {
    const upstream = await fetch(upstreamUrl, {
      method,
      headers,
      body,
      redirect: 'manual',
    })
    const responseHeaders = filteredHeaders(upstream.headers)
    const responseBody = await upstream.arrayBuffer()

    if (path === 'auth/login' && upstream.ok) {
      try {
        const result = JSON.parse(new TextDecoder().decode(responseBody))
        if (typeof result.token === 'string' && result.token) {
          setCookie(event, 'nyle_admin_token', result.token, {
            httpOnly: true,
            secure: process.env.NODE_ENV === 'production',
            sameSite: 'lax',
            path: '/',
            maxAge: 60 * 60 * 24,
          })
        }
      } catch {
        // Keep the upstream response intact; the UI will report malformed JSON.
      }
    }
    if (path === 'auth/logout') deleteCookie(event, 'nyle_admin_token', { path: '/' })

    return new Response(responseBody, {
      status: upstream.status,
      statusText: upstream.statusText,
      headers: responseHeaders,
    })
  } catch (error) {
    throw createError({
      statusCode: 502,
      statusMessage: 'Unable to reach the configured Go API.',
      data: { detail: error instanceof Error ? error.message : 'Unknown upstream error' },
    })
  }
})
