import { useQuery } from '@tanstack/react-query'
import {
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { analyticsApi } from '../api/analytics'
import { useAuthStore } from '../store/auth'

const CURRENCY = new Intl.NumberFormat('ru-RU', {
  style: 'currency',
  currency: 'RUB',
  maximumFractionDigits: 0,
})

const NUMBER = new Intl.NumberFormat('ru-RU')

export function Dashboard() {
  const { user } = useAuthStore()

  const summaryQ = useQuery({
    queryKey: ['analytics', 'summary'],
    queryFn: () => analyticsApi.summary(),
  })
  const revenueQ = useQuery({
    queryKey: ['analytics', 'revenue'],
    queryFn: () => analyticsApi.revenue(),
  })
  const topQ = useQuery({
    queryKey: ['analytics', 'top', 10],
    queryFn: () => analyticsApi.topProducts(10),
  })

  return (
    <section>
      <h2>Главная</h2>
      <p className="hint">Здравствуйте, {user?.full_name || user?.email}.</p>

      <div className="stat-grid">
        <StatCard
          label="Выручка за всё время"
          value={summaryQ.data && CURRENCY.format(summaryQ.data.revenue_total)}
          loading={summaryQ.isLoading}
          error={summaryQ.isError}
        />
        <StatCard
          label="Выручка за 30 дней"
          value={summaryQ.data && CURRENCY.format(summaryQ.data.revenue_month)}
          loading={summaryQ.isLoading}
          error={summaryQ.isError}
        />
        <StatCard
          label="Заказов за 30 дней"
          value={summaryQ.data && NUMBER.format(summaryQ.data.orders_month)}
          loading={summaryQ.isLoading}
          error={summaryQ.isError}
        />
        <StatCard
          label="Средний чек (30 дней)"
          value={summaryQ.data && CURRENCY.format(summaryQ.data.avg_order_month)}
          loading={summaryQ.isLoading}
          error={summaryQ.isError}
        />
      </div>

      <h3 className="chart-title">Выручка по дням (последние 30)</h3>
      {revenueQ.isLoading && <p className="hint">Загрузка…</p>}
      {revenueQ.isError && <p className="error">Ошибка загрузки графика.</p>}
      {revenueQ.data && revenueQ.data.length === 0 && (
        <p className="hint">Нет оплаченных заказов за период.</p>
      )}
      {revenueQ.data && revenueQ.data.length > 0 && (
        <div className="chart-wrap">
          <ResponsiveContainer width="100%" height={240}>
            <LineChart
              data={revenueQ.data}
              margin={{ top: 8, right: 16, bottom: 8, left: 0 }}
            >
              <CartesianGrid stroke="#262a33" strokeDasharray="3 3" />
              <XAxis dataKey="date" stroke="#9ca3af" fontSize={12} />
              <YAxis stroke="#9ca3af" fontSize={12} />
              <Tooltip
                contentStyle={{ background: '#171a21', border: '1px solid #262a33' }}
                formatter={(v: number) => CURRENCY.format(v)}
              />
              <Line
                type="monotone"
                dataKey="revenue"
                stroke="#7c3aed"
                strokeWidth={2}
                dot={false}
              />
            </LineChart>
          </ResponsiveContainer>
        </div>
      )}

      <h3 className="chart-title">Топ-10 товаров по выручке</h3>
      {topQ.isLoading && <p className="hint">Загрузка…</p>}
      {topQ.isError && <p className="error">Ошибка загрузки топа.</p>}
      {topQ.data && topQ.data.length === 0 && (
        <p className="hint">Пока нет данных по продажам.</p>
      )}
      {topQ.data && topQ.data.length > 0 && (
        <div className="chart-wrap">
          <ResponsiveContainer width="100%" height={320}>
            <BarChart
              data={topQ.data}
              layout="vertical"
              margin={{ top: 8, right: 16, bottom: 8, left: 140 }}
            >
              <CartesianGrid stroke="#262a33" strokeDasharray="3 3" />
              <XAxis type="number" stroke="#9ca3af" fontSize={12} />
              <YAxis
                type="category"
                dataKey="name"
                stroke="#9ca3af"
                fontSize={12}
                width={140}
              />
              <Tooltip
                contentStyle={{ background: '#171a21', border: '1px solid #262a33' }}
                formatter={(v: number) => CURRENCY.format(v)}
              />
              <Bar dataKey="revenue" fill="#10b981" />
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}
    </section>
  )
}

interface StatCardProps {
  label: string
  value?: string
  loading: boolean
  error: boolean
}

function StatCard({ label, value, loading, error }: StatCardProps) {
  return (
    <div className="stat-card">
      <div className="stat-label">{label}</div>
      <div className="stat-value">
        {loading ? '…' : error ? '—' : value ?? '0'}
      </div>
    </div>
  )
}
