import { api } from './client'
import type { User, UserPage } from './types'

export const usersApi = {
  async list(params: { q?: string; limit?: number; offset?: number } = {}): Promise<UserPage> {
    const { data } = await api.get<UserPage>('/api/v1/admin/users', { params })
    return data
  },
  async setActive(id: string, isActive: boolean): Promise<User> {
    const { data } = await api.patch<User>(`/api/v1/admin/users/${id}`, { is_active: isActive })
    return data
  },
}
