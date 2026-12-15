import type { ReactNode } from 'react';
import { Link, Navigate, NavLink, Route, Routes, useLocation } from 'react-router-dom';
import { useAuth } from './auth';
import CatalogPage from './pages/CatalogPage';
import ProductPage from './pages/ProductPage';
import AuthPage from './pages/AuthPage';
import ProductFormPage from './pages/ProductFormPage';
import CollectionPage from './pages/CollectionPage';
import { Ghost404, Loading, MemeState } from './memes';

function RequireAuth({ children }: { children: ReactNode }) {
  const { user, loading } = useAuth();
  const location = useLocation();
  if (loading) return <Loading />;
  if (!user) return <Navigate to="/login" state={{ from: location.pathname }} replace />;
  return <>{children}</>;
}

export default function App() {
  const { user, logout } = useAuth();

  return (
    <>
      <header className="header">
        <div className="container header-inner">
          <Link to="/" className="logo">
            <span className="logo-mark">◆</span> Лавка
          </Link>
          <nav className="nav">
            <NavLink to="/" end>
              Каталог
            </NavLink>
            {user && <NavLink to="/my">Мои товары</NavLink>}
            {user && <NavLink to="/favorites">Избранное</NavLink>}
          </nav>
          <div className="header-actions">
            {user ? (
              <>
                <Link to="/products/new" className="btn btn-primary btn-sm">
                  + Разместить
                </Link>
                <span className="user-email" title={user.email}>
                  {user.email}
                </span>
                <button className="btn btn-ghost btn-sm" onClick={logout}>
                  Выйти
                </button>
              </>
            ) : (
              <Link to="/login" className="btn btn-primary btn-sm">
                Войти
              </Link>
            )}
          </div>
        </div>
      </header>

      <main className="container main">
        <Routes>
          <Route path="/" element={<CatalogPage />} />
          <Route path="/login" element={<AuthPage />} />
          <Route path="/products/:id" element={<ProductPage />} />
          <Route
            path="/products/new"
            element={
              <RequireAuth>
                <ProductFormPage />
              </RequireAuth>
            }
          />
          <Route
            path="/products/:id/edit"
            element={
              <RequireAuth>
                <ProductFormPage />
              </RequireAuth>
            }
          />
          <Route
            path="/my"
            element={
              <RequireAuth>
                <CollectionPage kind="mine" />
              </RequireAuth>
            }
          />
          <Route
            path="/favorites"
            element={
              <RequireAuth>
                <CollectionPage kind="favorites" />
              </RequireAuth>
            }
          />
          <Route
            path="*"
            element={
              <MemeState art={<Ghost404 />} title="404: тут ничего нет">
                Даже привидение заблудилось. <Link to="/">Вернуться в каталог</Link>
              </MemeState>
            }
          />
        </Routes>
      </main>

      <footer className="footer container">Лавка · учебный маркетплейс на Go + React</footer>
    </>
  );
}
