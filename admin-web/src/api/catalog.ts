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
  async uploadImage(id: string, file: File): Promise<{ url: string; urls: string[] }> {
    const form = new FormData()
    form.append('photo', file)
    const { data } = await api.post<{ url: string; urls: string[] }>(
      `/api/v1/admin/products/${id}/images`,
      form,
      { headers: { 'Content-Type': 'multipart/form-data' } },
    )
    return data
  },
  async reorderImages(id: string, urls: string[]): Promise<{ urls: string[] }> {
    const { data } = await api.put<{ urls: string[] }>(
      `/api/v1/admin/products/${id}/images`,
      { urls },
    )
    return data
  },
  async deleteImage(id: string, url: string): Promise<{ urls: string[] }> {
    const { data } = await api.delete<{ urls: string[] }>(
      `/api/v1/admin/products/${id}/images`,
      { data: { url } },
    )
    return data
  },
}
