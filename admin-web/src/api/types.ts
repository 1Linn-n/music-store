export interface User {
  id: string
  email: string
  full_name: string
  phone: string
  role: 'customer' | 'admin' | 'warehouse'
  created_at: string
  updated_at: string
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
