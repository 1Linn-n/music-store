export interface User {
  id: string
  email: string
  full_name: string
  phone: string
  role: 'customer' | 'admin' | 'warehouse'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface UserPage {
  items: User[]
  total: number
  limit: number
  offset: number
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface AuthResponse {
  user: User
  tokens: TokenPair
}

export interface Category {
  id: string
  parent_id?: string | null
  name: string
  slug: string
  created_at: string
}

export interface Product {
  id: string
  category_id: string
  sku: string
  name: string
  brand: string
  description: string
  price: number
  stock: number
  image_urls: string[]
  attrs: Record<string, unknown>
  active: boolean
  created_at: string
  updated_at: string
}

export interface ProductPage {
  items: Product[]
  total: number
  limit: number
  offset: number
}

export type OrderStatus =
  | 'pending'
  | 'paid'
  | 'packed'
  | 'shipped'
  | 'delivered'
  | 'cancelled'

export type DeliveryMethod = 'courier' | 'pickup' | 'post'

export interface OrderSummary {
  id: string
  user_id: string
  status: OrderStatus
  total: number
  currency: string
  delivery_method: DeliveryMethod | ''
  customer_name: string
  customer_phone: string
  notes: string
  created_at: string
  updated_at: string
}

export interface OrderItem {
  id: string
  order_id: string
  product_id: string
  sku: string
  name: string
  brand: string
  price: number
  qty: number
  created_at: string
}

export interface OrderDetail extends OrderSummary {
  delivery_address: Record<string, unknown> | null
  items: OrderItem[]
}

export interface OrderStatusLogEntry {
  id: number
  order_id: string
  from_status: string
  to_status: string
  actor_id?: string | null
  note: string
  created_at: string
}

export interface AdminOrderView {
  order: OrderDetail
  status_log: OrderStatusLogEntry[]
}

export interface OrderPage {
  items: OrderSummary[]
  total: number
  limit: number
  offset: number
}

export interface Review {
  id: string
  product_id: string
  user_id: string
  rating: number
  text: string
  photo_urls: string[]
  hidden: boolean
  created_at: string
  updated_at: string
  author_name: string
}

export interface ReviewPage {
  items: Review[]
  total: number
  limit: number
  offset: number
}
