import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { catalogApi } from '../api/catalog'
import { ImageManager } from '../components/ImageManager'

export function ProductEdit() {
  const { id = '' } = useParams<{ id: string }>()
  const nav = useNavigate()
  const qc = useQueryClient()

  const productQ = useQuery({
    queryKey: ['product', id],
    queryFn: () => catalogApi.product(id),
    enabled: id !== '',
  })

  const [imageUrls, setImageUrls] = useState<string[]>([])

  useEffect(() => {
    if (productQ.data) setImageUrls(productQ.data.image_urls ?? [])
  }, [productQ.data])

  const uploadMut = useMutation({
    mutationFn: (file: File) => catalogApi.uploadImage(id, file),
    onSuccess: (data) => {
      setImageUrls(data.urls)
      qc.invalidateQueries({ queryKey: ['product', id] })
      qc.invalidateQueries({ queryKey: ['products'] })
    },
  })

  const reorderMut = useMutation({
    mutationFn: (urls: string[]) => catalogApi.reorderImages(id, urls),
    onSuccess: (data) => {
      setImageUrls(data.urls)
      qc.invalidateQueries({ queryKey: ['product', id] })
    },
  })

  const deleteMut = useMutation({
    mutationFn: (url: string) => catalogApi.deleteImage(id, url),
    onSuccess: (data) => {
      setImageUrls(data.urls)
      qc.invalidateQueries({ queryKey: ['product', id] })
      qc.invalidateQueries({ queryKey: ['products'] })
    },
  })

  if (productQ.isLoading) return <p>Загрузка…</p>
  if (productQ.isError || !productQ.data) return <p className="error">Не удалось загрузить товар.</p>

  const p = productQ.data
  return (
    <section>
      <button type="button" className="link-btn" onClick={() => nav(-1)}>← Назад</button>
      <h2>{p.name}</h2>
      <p className="hint">
        SKU: <code>{p.sku}</code> · Бренд: {p.brand || '—'} · Цена: {p.price.toLocaleString('ru-RU')} ₽
      </p>

      <h3>Картинки</h3>
      <ImageManager
        urls={imageUrls}
        uploading={uploadMut.isPending}
        saving={reorderMut.isPending}
        error={
          uploadMut.error?.message ||
          reorderMut.error?.message ||
          deleteMut.error?.message ||
          null
        }
        onUpload={(file) => uploadMut.mutate(file)}
        onReorder={(urls) => {
          setImageUrls(urls)
        }}
        onSaveOrder={(urls) => reorderMut.mutate(urls)}
        onRemove={(url) => deleteMut.mutate(url)}
      />
    </section>
  )
}
