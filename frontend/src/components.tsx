import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { formatPrice, type Product } from './api';
import { MemeState, ProductMeme, ShrugCat } from './memes';

export function ProductCard({ product }: { product: Product }) {
  const cover = product.images[0]?.url;
  return (
    <Link to={`/products/${product.id}`} className="card product-card">
      <div className="product-cover">
        {cover ? (
          <img src={cover} alt={product.title} loading="lazy" />
        ) : (
          <ProductMeme category={product.category.slug} />
        )}
        {product.is_favorite && <span className="fav-badge">♥</span>}
      </div>
      <div className="product-body">
        <div className="product-price">{formatPrice(product.price)}</div>
        <div className="product-title">{product.title}</div>
        <div className="product-meta">{product.category.name}</div>
      </div>
    </Link>
  );
}

export function ProductGrid({
  items,
  empty,
  emptyArt,
  emptyTitle = 'Пусто',
}: {
  items: Product[];
  empty: ReactNode;
  emptyArt?: ReactNode;
  emptyTitle?: string;
}) {
  if (items.length === 0) {
    return (
      <MemeState art={emptyArt ?? <ShrugCat />} title={emptyTitle}>
        {empty}
      </MemeState>
    );
  }
  return (
    <div className="grid">
      {items.map((p) => (
        <ProductCard key={p.id} product={p} />
      ))}
    </div>
  );
}

export function Pagination({
  page,
  totalPages,
  onChange,
}: {
  page: number;
  totalPages: number;
  onChange: (page: number) => void;
}) {
  if (totalPages <= 1) return null;
  const pages: number[] = [];
  const from = Math.max(1, page - 2);
  const to = Math.min(totalPages, page + 2);
  for (let i = from; i <= to; i++) pages.push(i);

  return (
    <nav className="pagination">
      <button className="btn btn-ghost btn-sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>
        ←
      </button>
      {from > 1 && <span className="muted">…</span>}
      {pages.map((p) => (
        <button
          key={p}
          className={`btn btn-sm ${p === page ? 'btn-primary' : 'btn-ghost'}`}
          onClick={() => onChange(p)}
        >
          {p}
        </button>
      ))}
      {to < totalPages && <span className="muted">…</span>}
      <button className="btn btn-ghost btn-sm" disabled={page >= totalPages} onClick={() => onChange(page + 1)}>
        →
      </button>
    </nav>
  );
}

export function FieldError({ error }: { error?: string }) {
  return error ? <div className="field-error">{error}</div> : null;
}
