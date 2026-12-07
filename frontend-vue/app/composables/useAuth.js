export function useAuth() {
  const api = useApi()
  const user = useState('authenticated-user', () => null)
  const loading = useState('auth-loading', () => true)
  const token = useCookie<string | null>('token', { sameSite: 'lax', maxAge: 60 * 60 * 24 * 7 })
  const refreshToken = useCookie<string | null>('refreshToken', { sameSite: 'lax', maxAge: 60 * 60 * 24 * 30 })

  async function loadUser() {
    if (!token.value) {
      user.value = null
      loading.value = false
      return
    }
    try {
      const response = await api('/auth/me')
      user.value = response?.data?.user || response?.user || null
    } catch {
      token.value = null
      refreshToken.value = null
      user.value = null
    } finally {
      loading.value = false
    }
  }

  onMounted(() => { void loadUser() })

  async function signIn(email, password) {
    const result = await api('/auth/login', { method: 'POST', body: { email, password } })
    token.value = result.token
    refreshToken.value = result.refreshToken
    user.value = result.data?.user || null
    return result
  }

  async function signInWithGoogle(idToken) {
    const result = await api('/auth/google', { method: 'POST', body: { id_token: idToken } })
    if (!result.token || !result.refreshToken || !result.data?.user) throw new Error('Google sign-in returned an invalid response.')
    token.value = result.token
    refreshToken.value = result.refreshToken
    user.value = result.data.user
    return result.data.user
  }

  async function signOut() {
    try { await api('/auth/logout', { method: 'POST' }) } catch { /* local sign-out remains available */ }
    token.value = null
    refreshToken.value = null
    user.value = null
    await navigateTo('/')
  }

  async function updateProfile(data) {
    const result = await api('/auth/update-me', { method: 'PATCH', body: data })
    user.value = result.data?.user || user.value
    return result
  }

  return { user, loading, token, refreshToken, loadUser, signIn, signInWithGoogle, signOut, updateProfile }
}
