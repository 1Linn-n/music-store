import { api } from './client'
import type {
  AdminOrderView,
  OrderPage,
  OrderStatus,
} from './types'

export interface ListOrdersParams {
  status?: OrderStatus | ''
  user_id?: string
  limit?: number
  offset?: number
}

export const STATUS_LABELS: Record<OrderStatus, string> = {
  pending: 'Ожидает оплаты',
  paid: 'Оплачен',
  packed: 'Собирается',
  shipped: 'Отправлен',
  delivered: 'Доставлен',
  cancelled: 'Отменён',
}

export const VALID_TRANSITIONS: Record<OrderStatus, OrderStatus[]> = {
  pending: ['paid', 'cancelled'],
  paid: ['packed', 'cancelled'],
  packed: ['shipped', 'cancelled'],
  shipped: ['delivered'],
  delivered: [],
  cancelled: [],
}

export const DELIVERY_LABELS: Record<string, string> = {
  courier: 'Курьер',
  pickup: 'Самовывоз',
  post: 'Почта',
}

export const ordersApi = {
  async list(params: ListOrdersParams = {}): Promise<OrderPage> {
    const { data } = await api.get<OrderPage>('/api/v1/admin/orders', { params })
    return data
  },
  async get(id: string): Promise<AdminOrderView> {
    const { data } = await api.get<AdminOrderView>(`/api/v1/admin/orders/${id}`)
    return data
  },
  async setStatus(id: string, status: OrderStatus, note = ''): Promise<void> {
    await api.patch(`/api/v1/admin/orders/${id}/status`, { status, note })
  },
}
