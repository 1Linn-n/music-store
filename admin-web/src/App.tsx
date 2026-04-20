import { Routes, Route, Link, Navigate } from 'react-router-dom'
import { Dashboard } from './pages/Dashboard'

/**
 * Корневой компонент admin-панели.
 *
 * На этапе 0 доступна только страница Dashboard с проверкой связи с backend.
 * Роуты /products, /orders, /users, /reviews добавляются в этапах 1-4.
 */
export default function App() {
  return (
    <div className="app">
      <header className="topbar">
        <h1>MusicStore Admin</h1>
        <nav>
          <Link to="/">Dashboard</Link>
        </nav>
      </header>
      <main className="content">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  )
}
