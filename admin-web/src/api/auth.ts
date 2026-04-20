import { api } from './client'
import type { AuthResponse, TokenPair, User } from './types'

export const authApi = {
  async login(email: string, password: string): Promise<AuthResponse> {
    const { data } = await api.post<AuthResponse>('/api/v1/auth/login', { email, password })
    return data
  },
  async me(): Promise<User> {
    const { data } = await api.get<{ user: User }>('/api/v1/auth/me')
    return data.user
  },
  async refresh(refreshToken: string): Promise<TokenPair> {
    const { data } = await api.post<{ tokens: TokenPair }>('/api/v1/auth/refresh', {
      refresh_token: refreshToken,
    })
    return data.tokens
  },
  async logout(): Promise<void> {
    await api.post('/api/v1/auth/logout')
  },
}
