import { useQuery } from '@tanstack/react-query'
import { catalogApi } from '../api/catalog'
import { useAuthStore } from '../store/auth'

export function Dashboard() {
  const { user } = useAuthStore()

  const categoriesQ = useQuery({
    queryKey: ['dashboard', 'categories'],
    queryFn: () => catalogApi.categories(),
  })

  const productsQ = useQuery({
    queryKey: ['dashboard', 'products-total'],
    queryFn: () => catalogApi.products({ limit: 1 }),
  })

  const activeQ = useQuery({
    queryKey: ['dashboard', 'products-active'],
    queryFn: async () => {
      const page = await catalogApi.products({ limit: 200 })
      return page.items.filter((p) => p.active).length
    },
  })

  return (
    <section>
      <h2>Главная</h2>
      <p className="hint">Здравствуйте, {user?.full_name || user?.email}.</p>
      <div className="stat-grid">
        <StatCard
          label="Категорий"
          value={categoriesQ.data?.length}
          loading={categoriesQ.isLoading}
          error={categoriesQ.isError}
        />
        <StatCard
          label="Товаров всего"
          value={productsQ.data?.total}
          loading={productsQ.isLoading}
          error={productsQ.isError}
        />
        <StatCard
          label="Активных товаров (из первых 200)"
          value={activeQ.data}
          loading={activeQ.isLoading}
          error={activeQ.isError}
        />
      </div>
      <p className="hint">
        Раздел «Заказы» уже доступен. Разделы «Пользователи» и «Отзывы» появятся в этапах 3–4 согласно плану работ (ПР 9).
      </p>
    </section>
  )
}

interface StatCardProps {
  label: string
  value?: number
  loading: boolean
  error: boolean
}

function StatCard({ label, value, loading, error }: StatCardProps) {
  return (
    <div className="stat-card">
      <div className="stat-label">{label}</div>
      <div className="stat-value">
        {loading ? '…' : error ? '—' : value ?? 0}
      </div>
    </div>
  )
}
