import { api } from './client'

export interface AnalyticsSummary {
  revenue_total: number
  revenue_month: number
  orders_month: number
  avg_order_month: number
}

export interface RevenuePoint {
  date: string
  revenue: number
  orders: number
}

export interface TopProduct {
  product_id: string
  name: string
  brand: string
  qty: number
  revenue: number
}

export const analyticsApi = {
  async summary(): Promise<AnalyticsSummary> {
    const { data } = await api.get<AnalyticsSummary>('/api/v1/admin/analytics/summary')
    return data
  },
  async revenue(params: { from?: string; to?: string } = {}): Promise<RevenuePoint[]> {
    const { data } = await api.get<RevenuePoint[]>('/api/v1/admin/analytics/revenue', { params })
    return data
  },
  async topProducts(limit = 10): Promise<TopProduct[]> {
    const { data } = await api.get<TopProduct[]>('/api/v1/admin/analytics/top-products', {
      params: { limit },
    })
    return data
  },
}
