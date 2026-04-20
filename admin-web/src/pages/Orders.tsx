import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { ordersApi, STATUS_LABELS } from '../api/orders'
import type { OrderStatus } from '../api/types'

const STATUS_OPTIONS: Array<{ value: OrderStatus | ''; label: string }> = [
  { value: '', label: 'Все статусы' },
  { value: 'pending', label: STATUS_LABELS.pending },
  { value: 'paid', label: STATUS_LABELS.paid },
  { value: 'packed', label: STATUS_LABELS.packed },
  { value: 'shipped', label: STATUS_LABELS.shipped },
  { value: 'delivered', label: STATUS_LABELS.delivered },
  { value: 'cancelled', label: STATUS_LABELS.cancelled },
]

export function Orders() {
  const [status, setStatus] = useState<OrderStatus | ''>('')

  const ordersQ = useQuery({
    queryKey: ['orders', status],
    queryFn: () => ordersApi.list({ status: status || undefined, limit: 100 }),
    placeholderData: (prev) => prev,
  })

  return (
    <section>
      <h2>Заказы</h2>
      <div className="filters">
        <select
          value={status}
          onChange={(e) => setStatus(e.target.value as OrderStatus | '')}
        >
          {STATUS_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      </div>

      {ordersQ.isLoading && <p>Загрузка…</p>}
      {ordersQ.isError && <p className="error">Ошибка загрузки заказов.</p>}

      {ordersQ.data && (
        <>
          <p className="hint">Всего: {ordersQ.data.total}</p>
          <table className="products-table">
            <thead>
              <tr>
                <th>№</th>
                <th>Получатель</th>
                <th>Телефон</th>
                <th>Сумма</th>
                <th>Статус</th>
                <th>Создан</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {ordersQ.data.items.map((o) => (
                <tr key={o.id}>
                  <td><code>{o.id.slice(0, 8)}</code></td>
                  <td>{o.customer_name || '—'}</td>
                  <td>{o.customer_phone || '—'}</td>
                  <td>{o.total.toLocaleString('ru-RU')} ₽</td>
                  <td>{STATUS_LABELS[o.status] ?? o.status}</td>
                  <td>{o.created_at.slice(0, 19).replace('T', ' ')}</td>
                  <td>
                    <Link to={`/orders/${o.id}`}>Открыть</Link>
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
