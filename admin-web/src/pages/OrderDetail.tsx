import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  DELIVERY_LABELS,
  STATUS_LABELS,
  VALID_TRANSITIONS,
  ordersApi,
} from '../api/orders'
import type { OrderStatus } from '../api/types'

export function OrderDetail() {
  const { id = '' } = useParams<{ id: string }>()
  const qc = useQueryClient()
  const [note, setNote] = useState('')
  const [error, setError] = useState<string | null>(null)

  const orderQ = useQuery({
    queryKey: ['order', id],
    queryFn: () => ordersApi.get(id),
    enabled: !!id,
  })

  const mutate = useMutation({
    mutationFn: (status: OrderStatus) => ordersApi.setStatus(id, status, note),
    onSuccess: async () => {
      setNote('')
      setError(null)
      await qc.invalidateQueries({ queryKey: ['order', id] })
      await qc.invalidateQueries({ queryKey: ['orders'] })
    },
    onError: (err) => {
      setError(extractError(err))
    },
  })

  if (orderQ.isLoading) return <p>Загрузка…</p>
  if (orderQ.isError || !orderQ.data) {
    return <p className="error">Не удалось загрузить заказ.</p>
  }

  const { order, status_log } = orderQ.data
  const next = VALID_TRANSITIONS[order.status] ?? []
  const addrLine = readAddressLine(order.delivery_address)

  return (
    <section>
      <p>
        <Link to="/orders">← Назад к списку заказов</Link>
      </p>
      <h2>Заказ № {order.id.slice(0, 8)}</h2>
      <div className="stat-grid">
        <div className="stat-card">
          <div className="stat-label">Статус</div>
          <div className="stat-value">{STATUS_LABELS[order.status] ?? order.status}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Сумма</div>
          <div className="stat-value">{order.total.toLocaleString('ru-RU')} ₽</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Создан</div>
          <div className="stat-value">
            {order.created_at.slice(0, 19).replace('T', ' ')}
          </div>
        </div>
      </div>

      <h3>Получатель</h3>
      <ul className="plain">
        <li><b>Имя:</b> {order.customer_name || '—'}</li>
        <li><b>Телефон:</b> {order.customer_phone || '—'}</li>
        <li>
          <b>Доставка:</b>{' '}
          {DELIVERY_LABELS[order.delivery_method] || order.delivery_method || '—'}
        </li>
        {addrLine && <li><b>Адрес:</b> {addrLine}</li>}
        {order.notes && <li><b>Комментарий:</b> {order.notes}</li>}
      </ul>

      <h3>Позиции</h3>
      <table className="products-table">
        <thead>
          <tr>
            <th>SKU</th>
            <th>Название</th>
            <th>Бренд</th>
            <th>Цена</th>
            <th>Кол-во</th>
            <th>Сумма</th>
          </tr>
        </thead>
        <tbody>
          {order.items.map((it) => (
            <tr key={it.id}>
              <td><code>{it.sku}</code></td>
              <td>{it.name}</td>
              <td>{it.brand}</td>
              <td>{it.price.toLocaleString('ru-RU')} ₽</td>
              <td>{it.qty}</td>
              <td>{(it.price * it.qty).toLocaleString('ru-RU')} ₽</td>
            </tr>
          ))}
        </tbody>
      </table>

      <h3>Изменить статус</h3>
      {next.length === 0 ? (
        <p className="hint">Для этого статуса нет допустимых переходов.</p>
      ) : (
        <div className="filters">
          <input
            type="text"
            placeholder="Комментарий к переходу (необязательно)"
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
          {next.map((s) => (
            <button
              key={s}
              type="button"
              disabled={mutate.isPending}
              onClick={() => mutate.mutate(s)}
            >
              {STATUS_LABELS[s]}
            </button>
          ))}
        </div>
      )}
      {error && <p className="error">{error}</p>}

      <h3>Журнал статусов</h3>
      {status_log.length === 0 ? (
        <p className="hint">Изменений ещё не было.</p>
      ) : (
        <table className="products-table">
          <thead>
            <tr>
              <th>Когда</th>
              <th>Было</th>
              <th>Стало</th>
              <th>Комментарий</th>
            </tr>
          </thead>
          <tbody>
            {status_log.map((l) => (
              <tr key={l.id}>
                <td>{l.created_at.slice(0, 19).replace('T', ' ')}</td>
                <td>{STATUS_LABELS[l.from_status as OrderStatus] || l.from_status || '—'}</td>
                <td>{STATUS_LABELS[l.to_status as OrderStatus] || l.to_status}</td>
                <td>{l.note}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}

function readAddressLine(addr: Record<string, unknown> | null): string {
  if (!addr) return ''
  const line = addr['line']
  return typeof line === 'string' ? line : ''
}

function extractError(err: unknown): string {
  if (
    typeof err === 'object' &&
    err !== null &&
    'response' in err &&
    typeof (err as { response?: { data?: { error?: string } } }).response?.data?.error === 'string'
  ) {
    return (err as { response: { data: { error: string } } }).response.data.error
  }
  if (err instanceof Error) return err.message
  return 'Ошибка'
}
