import { api } from './client'
import type { Category, Product, ProductPage } from './types'

export interface ListProductsParams {
  q?: string
  category_id?: string
  brand?: string
  min_price?: number
  max_price?: number
  limit?: number
  offset?: number
  sort?: 'name' | 'price' | 'created_at'
  order?: 'asc' | 'desc'
}

export const catalogApi = {
  async categories(): Promise<Category[]> {
    const { data } = await api.get<{ categories: Category[] }>('/api/v1/categories')
    return data.categories
  },
  async products(params: ListProductsParams = {}): Promise<ProductPage> {
    const { data } = await api.get<ProductPage>('/api/v1/products', { params })
    return data
  },
  async product(id: string): Promise<Product> {
    const { data } = await api.get<Product>(`/api/v1/products/${id}`)
    return data
  },
  async createProduct(body: Partial<Product>): Promise<Product> {
    const { data } = await api.post<Product>('/api/v1/products', body)
    return data
  },
  async updateProduct(id: string, body: Partial<Product>): Promise<Product> {
    const { data } = await api.put<Product>(`/api/v1/products/${id}`, body)
    return data
  },
  async deleteProduct(id: string): Promise<void> {
    await api.delete(`/api/v1/products/${id}`)
  },
}
