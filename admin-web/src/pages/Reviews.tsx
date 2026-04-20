import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { reviewsApi } from '../api/reviews'
import type { Review } from '../api/types'

type Filter = 'all' | 'visible' | 'hidden'

export function Reviews() {
  const [filter, setFilter] = useState<Filter>('all')
  const qc = useQueryClient()

  const reviewsQ = useQuery({
    queryKey: ['reviews', filter],
    queryFn: () =>
      reviewsApi.list({
        only_visible: filter === 'visible',
        limit: 100,
      }),
    placeholderData: (prev) => prev,
  })

  const hideM = useMutation({
    mutationFn: (id: string) => reviewsApi.hide(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['reviews'] }),
  })
  const showM = useMutation({
    mutationFn: (id: string) => reviewsApi.show(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['reviews'] }),
  })
  const delM = useMutation({
    mutationFn: (id: string) => reviewsApi.remove(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['reviews'] }),
  })

  const items: Review[] = reviewsQ.data?.items ?? []
  const filtered = filter === 'hidden' ? items.filter((r) => r.hidden) : items

  return (
    <section>
      <h2>Отзывы</h2>
      <div className="filters">
        <label>
          <input
            type="radio"
            name="review-filter"
            checked={filter === 'all'}
            onChange={() => setFilter('all')}
          />
          Все
        </label>
        <label>
          <input
            type="radio"
            name="review-filter"
            checked={filter === 'visible'}
            onChange={() => setFilter('visible')}
          />
          Только видимые
        </label>
        <label>
          <input
            type="radio"
            name="review-filter"
            checked={filter === 'hidden'}
            onChange={() => setFilter('hidden')}
          />
          Только скрытые
        </label>
      </div>

      {reviewsQ.isLoading && <p>Загрузка…</p>}
      {reviewsQ.isError && <p className="error">Ошибка загрузки отзывов.</p>}

      {reviewsQ.data && (
        <>
          <p className="hint">Показано: {filtered.length} из {reviewsQ.data.total}</p>
          <table className="products-table">
            <thead>
              <tr>
                <th>Оценка</th>
                <th>Автор</th>
                <th>Товар</th>
                <th>Текст</th>
                <th>Фото</th>
                <th>Статус</th>
                <th>Создан</th>
                <th>Действия</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((r) => (
                <tr key={r.id} className={r.hidden ? 'row-hidden' : undefined}>
                  <td>{'★'.repeat(r.rating)}{'☆'.repeat(5 - r.rating)}</td>
                  <td>{r.author_name || '—'}</td>
                  <td><code>{r.product_id.slice(0, 8)}</code></td>
                  <td style={{ maxWidth: 360 }}>{r.text || <em>—</em>}</td>
                  <td>
                    {r.photo_urls.length === 0
                      ? '—'
                      : r.photo_urls.map((u, i) => (
                          <a key={u} href={u} target="_blank" rel="noreferrer">
                            #{i + 1}{' '}
                          </a>
                        ))}
                  </td>
                  <td>{r.hidden ? 'Скрыт' : 'Виден'}</td>
                  <td>{r.created_at.slice(0, 19).replace('T', ' ')}</td>
                  <td>
                    {r.hidden ? (
                      <button
                        type="button"
                        className="link-btn"
                        onClick={() => showM.mutate(r.id)}
                        disabled={showM.isPending}
                      >
                        Показать
                      </button>
                    ) : (
                      <button
                        type="button"
                        className="link-btn"
                        onClick={() => hideM.mutate(r.id)}
                        disabled={hideM.isPending}
                      >
                        Скрыть
                      </button>
                    )}
                    {' · '}
                    <button
                      type="button"
                      className="link-btn"
                      onClick={() => {
                        if (confirm('Удалить отзыв безвозвратно?')) {
                          delM.mutate(r.id)
                        }
                      }}
                      disabled={delM.isPending}
                    >
                      Удалить
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </section>
  )
}
