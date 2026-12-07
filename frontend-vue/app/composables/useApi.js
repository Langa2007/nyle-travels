export function useApi() {
  const requestFetch = useRequestFetch()
  const token = useCookie<string | null>('token')
  const refreshToken = useCookie<string | null>('refreshToken')

  return async function api(path, options = {}) {
    const url = `/api/proxy/${path.replace(/^\/+/, '')}`
    const send = (accessToken = token.value) => {
      const headers = new Headers(options.headers)
      if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
      headers.set('Accept', 'application/json')
      return requestFetch(url, { ...options, headers })
    }
    try {
      return await send()
    } catch (failure) {
      const status = failure?.statusCode || failure?.status || failure?.response?.status
      const authRequest = /\/auth\/(register|login|google|refresh-token)(\/|$)/.test(path)
      if (status !== 401 || authRequest || !refreshToken.value) throw failure
      try {
        const renewed = await requestFetch<any>('/api/proxy/auth/refresh-token', {
          method: 'POST',
          body: { refreshToken: refreshToken.value },
        })
        if (!renewed?.token || !renewed?.refreshToken) throw new Error('Invalid refresh response.')
        token.value = renewed.token
        refreshToken.value = renewed.refreshToken
        return await send(renewed.token)
      } catch (refreshFailure) {
        token.value = null
        refreshToken.value = null
        if (import.meta.client) await navigateTo('/login')
        throw refreshFailure
      }
    }
  }
}

export function payloadData(payload) {
  return payload?.data?.data ?? payload?.data ?? payload
}
