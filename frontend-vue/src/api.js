import axios from 'axios'
const api = axios.create({ baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:5000/api', timeout: 15000 })
export async function getList(path) { const { data } = await api.get(path); return data.data || [] }
export async function getOne(path) { const { data } = await api.get(path); return data.data }
export async function post(path, payload) { const { data } = await api.post(path, payload); return data }
export default api
