import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'

interface HealthResponse {
  status: string
  service: string
}

/**
 * Dashboard — стартовая страница админки.
 *
 * На этапе 0 показывает только состояние backend-сервисов (auth, catalog).
 * В этапе 4 заменяется на полноценный дашборд с графиками продаж.
 */
export function Dashboard() {
  const auth = useHealth('auth', '/api/v1/auth/healthz')
  const catalog = useHealth('catalog', '/api/v1/catalog/healthz')

  return (
    <section>
      <h2>Состояние сервисов</h2>
      <ul className="service-list">
        <ServiceRow name="Auth" data={auth.data} isLoading={auth.isLoading} isError={auth.isError} />
        <ServiceRow name="Catalog" data={catalog.data} isLoading={catalog.isLoading} isError={catalog.isError} />
      </ul>
      <p className="hint">
        На этапе 0 реализован только health-check. Бизнес-страницы (товары, заказы, пользователи, отзывы) появятся по мере разработки.
      </p>
    </section>
  )
}

function useHealth(name: string, path: string) {
  return useQuery<HealthResponse>({
    queryKey: ['health', name],
    queryFn: async () => {
      const res = await api.get<HealthResponse>(path)
      return res.data
    },
    refetchInterval: 10_000,
  })
}

interface ServiceRowProps {
  name: string
  data?: HealthResponse
  isLoading: boolean
  isError: boolean
}

function ServiceRow({ name, data, isLoading, isError }: ServiceRowProps) {
  const status = isLoading ? '…' : isError ? 'DOWN' : data?.status?.toUpperCase()
  const cls = isLoading ? 'pending' : isError ? 'down' : 'up'
  return (
    <li className={`service-row service-row--${cls}`}>
      <span className="service-name">{name}</span>
      <span className="service-status">{status}</span>
    </li>
  )
}
