import { api } from './client'
import type { ReviewPage } from './types'

export interface ListReviewsParams {
  product_id?: string
  only_visible?: boolean
  limit?: number
  offset?: number
}

export const reviewsApi = {
  async list(params: ListReviewsParams = {}): Promise<ReviewPage> {
    const { data } = await api.get<ReviewPage>('/api/v1/admin/reviews', {
      params: {
        product_id: params.product_id || undefined,
        only_visible: params.only_visible ? 'true' : undefined,
        limit: params.limit,
        offset: params.offset,
      },
    })
    return data
  },
  async hide(id: string): Promise<void> {
    await api.post(`/api/v1/admin/reviews/${id}/hide`)
  },
  async show(id: string): Promise<void> {
    await api.post(`/api/v1/admin/reviews/${id}/show`)
  },
  async remove(id: string): Promise<void> {
    await api.delete(`/api/v1/admin/reviews/${id}`)
  },
}
