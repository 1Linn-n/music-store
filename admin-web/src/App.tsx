import { Routes, Route, Link, Navigate, useLocation, useNavigate } from 'react-router-dom'
import type { ReactElement } from 'react'
import { Dashboard } from './pages/Dashboard'
import { Login } from './pages/Login'
import { OrderDetail } from './pages/OrderDetail'
import { Orders } from './pages/Orders'
import { ProductEdit } from './pages/ProductEdit'
import { Products } from './pages/Products'
import { Reviews } from './pages/Reviews'
import { Users } from './pages/Users'
import { useAuthStore } from './store/auth'
import { authApi } from './api/auth'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        path="/"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <Dashboard />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/products"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <Products />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/products/:id"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <ProductEdit />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/orders"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <Orders />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/orders/:id"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <OrderDetail />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/reviews"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <Reviews />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/users"
        element={
          <ProtectedRoute>
            <AdminLayout>
              <Users />
            </AdminLayout>
          </ProtectedRoute>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

function ProtectedRoute({ children }: { children: ReactElement }) {
  const loc = useLocation()
  const { accessToken, user } = useAuthStore()
  if (!accessToken || user?.role !== 'admin') {
    return <Navigate to="/login" replace state={{ from: loc.pathname }} />
  }
  return children
}

function AdminLayout({ children }: { children: ReactElement }) {
  const { user, clear } = useAuthStore()
  const nav = useNavigate()

  async function onLogout() {
    try {
      await authApi.logout()
    } catch {
      // no-op: локальный logout выполняем в любом случае
    }
    clear()
    nav('/login', { replace: true })
  }

  return (
    <div className="app">
      <header className="topbar">
        <h1>MusicStore Admin</h1>
        <nav>
          <Link to="/">Dashboard</Link>
          <Link to="/products">Товары</Link>
          <Link to="/orders">Заказы</Link>
          <Link to="/reviews">Отзывы</Link>
          <Link to="/users">Пользователи</Link>
        </nav>
        <div className="user-box">
          <span className="user-email">{user?.email}</span>
          <button type="button" className="link-btn" onClick={onLogout}>
            Выйти
          </button>
        </div>
      </header>
      <main className="content">{children}</main>
    </div>
  )
}
