export function useAdminApi() {
  const config = useRuntimeConfig()
  const request = import.meta.server ? useRequestFetch() : $fetch

  function call(path, options = {}) {
    const base = config.public.apiBase.replace(/\/+$/, '')
    const normalizedPath = path.startsWith('/') ? path : `/${path}`
    return request(`${base}${normalizedPath}`, options)
  }

  return {
    get: (path, query) => call(path, { method: 'GET', query }),
    post: (path, body, options = {}) => call(path, { method: 'POST', body, ...options }),
    put: (path, body, options = {}) => call(path, { method: 'PUT', body, ...options }),
    patch: (path, body, options = {}) => call(path, { method: 'PATCH', body, ...options }),
    delete: (path) => call(path, { method: 'DELETE' }),
  }
}
