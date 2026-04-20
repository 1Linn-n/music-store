import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { catalogApi } from '../api/catalog'

export function Products() {
  const [query, setQuery] = useState('')
  const [categoryId, setCategoryId] = useState<string>('')

  const categoriesQ = useQuery({
    queryKey: ['categories'],
    queryFn: () => catalogApi.categories(),
  })

  const productsQ = useQuery({
    queryKey: ['products', query, categoryId],
    queryFn: () =>
      catalogApi.products({
        q: query || undefined,
        category_id: categoryId || undefined,
        limit: 50,
      }),
    placeholderData: (prev) => prev,
  })

  return (
    <section>
      <h2>Товары</h2>
      <div className="filters">
        <input
          type="search"
          placeholder="Поиск по названию/бренду"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <select value={categoryId} onChange={(e) => setCategoryId(e.target.value)}>
          <option value="">Все категории</option>
          {categoriesQ.data?.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
      </div>

      {productsQ.isLoading && <p>Загрузка…</p>}
      {productsQ.isError && <p className="error">Ошибка загрузки товаров.</p>}

      {productsQ.data && (
        <>
          <p className="hint">Всего: {productsQ.data.total}</p>
          <table className="products-table">
            <thead>
              <tr>
                <th>SKU</th>
                <th>Название</th>
                <th>Бренд</th>
                <th>Цена</th>
                <th>Остаток</th>
                <th>Статус</th>
              </tr>
            </thead>
            <tbody>
              {productsQ.data.items.map((p) => (
                <tr key={p.id}>
                  <td><code>{p.sku}</code></td>
                  <td>
                    <Link to={`/products/${p.id}`}>{p.name}</Link>
                  </td>
                  <td>{p.brand}</td>
                  <td>{p.price.toLocaleString('ru-RU')} ₽</td>
                  <td>{p.stock}</td>
                  <td>{p.active ? 'Активен' : 'Скрыт'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </section>
  )
}
