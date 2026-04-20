import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { usersApi } from '../api/users'

const ROLE_LABEL: Record<string, string> = {
  customer: 'Покупатель',
  warehouse: 'Склад',
  admin: 'Админ',
}

export function Users() {
  const [query, setQuery] = useState('')
  const qc = useQueryClient()

  const usersQ = useQuery({
    queryKey: ['admin-users', query],
    queryFn: () => usersApi.list({ q: query || undefined, limit: 100 }),
    placeholderData: (prev) => prev,
  })

  const toggleMut = useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) =>
      usersApi.setActive(id, active),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin-users'] })
    },
  })

  return (
    <section>
      <h2>Пользователи</h2>
      <div className="filters">
        <input
          type="search"
          placeholder="Поиск по email или имени"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
      </div>

      {usersQ.isLoading && <p>Загрузка…</p>}
      {usersQ.isError && <p className="error">Ошибка загрузки.</p>}

      {usersQ.data && (
        <>
          <p className="hint">Всего: {usersQ.data.total}</p>
          <table className="products-table">
            <thead>
              <tr>
                <th>Email</th>
                <th>Имя</th>
                <th>Роль</th>
                <th>Статус</th>
                <th>Создан</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {usersQ.data.items.map((u) => (
                <tr key={u.id} className={u.is_active ? '' : 'row-hidden'}>
                  <td>{u.email}</td>
                  <td>{u.full_name || '—'}</td>
                  <td>{ROLE_LABEL[u.role] ?? u.role}</td>
                  <td>{u.is_active ? 'Активен' : 'Заблокирован'}</td>
                  <td>{u.created_at.slice(0, 10)}</td>
                  <td>
                    <button
                      type="button"
                      className="link-btn"
                      disabled={toggleMut.isPending}
                      onClick={() =>
                        toggleMut.mutate({ id: u.id, active: !u.is_active })
                      }
                    >
                      {u.is_active ? 'Заблокировать' : 'Разблокировать'}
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
