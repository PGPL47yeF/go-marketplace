import { useEffect, useState, type FormEvent } from 'react';
import { useSearchParams } from 'react-router-dom';
import { api, errorText, type Category, type ProductPage } from '../api';
import { Pagination, ProductGrid } from '../components';
import { Loading, SwagBag } from '../memes';

const PAGE_SIZE = 12;

export default function CatalogPage() {
  const [params, setParams] = useSearchParams();
  const [categories, setCategories] = useState<Category[]>([]);
  const [data, setData] = useState<ProductPage | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const q = params.get('q') ?? '';
  const category = params.get('category_id') ?? '';
  const minPrice = params.get('min_price') ?? '';
  const maxPrice = params.get('max_price') ?? '';
  const sort = params.get('sort') ?? 'newest';
  const page = Number(params.get('page') ?? '1') || 1;

  const [search, setSearch] = useState(q);
  const [min, setMin] = useState(minPrice);
  const [max, setMax] = useState(maxPrice);

  useEffect(() => {
    api.categories().then(setCategories).catch(() => undefined);
  }, []);

  useEffect(() => {
    setSearch(q);
    setMin(minPrice);
    setMax(maxPrice);
  }, [q, minPrice, maxPrice]);

  useEffect(() => {
    setLoading(true);
    setError('');
    api
      .products({ q, category_id: category, min_price: minPrice, max_price: maxPrice, sort, page, page_size: PAGE_SIZE })
      .then(setData)
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [q, category, minPrice, maxPrice, sort, page]);

  const update = (patch: Record<string, string>) => {
    const next = new URLSearchParams(params);
    Object.entries(patch).forEach(([k, v]) => (v ? next.set(k, v) : next.delete(k)));
    if (!('page' in patch)) next.delete('page');
    setParams(next);
  };

  const submit = (e: FormEvent) => {
    e.preventDefault();
    update({ q: search.trim(), min_price: min, max_price: max });
  };

  return (
    <>
      <section className="hero">
        <div className="hero-mascot">
          <SwagBag />
        </div>
        <h1>Найдётся всё</h1>
        <p className="hero-sub">Даже то, что вам не нужно. Особенно то, что вам не нужно.</p>
        <form className="search-bar" onSubmit={submit}>
          <input
            type="search"
            placeholder="Поиск по названию, например «iphone»"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <button className="btn btn-primary" type="submit">
            Найти
          </button>
        </form>
        <div className="chips">
          <button className={`chip ${category === '' ? 'active' : ''}`} onClick={() => update({ category_id: '' })}>
            Все
          </button>
          {categories.map((c) => (
            <button
              key={c.id}
              className={`chip ${category === String(c.id) ? 'active' : ''}`}
              onClick={() => update({ category_id: String(c.id) })}
            >
              {c.name}
            </button>
          ))}
        </div>
      </section>

      <form className="toolbar" onSubmit={submit}>
        <div className="price-range">
          <span className="muted">Цена, ₽</span>
          <input type="number" min="0" placeholder="от" value={min} onChange={(e) => setMin(e.target.value)} />
          <span className="muted">—</span>
          <input type="number" min="0" placeholder="до" value={max} onChange={(e) => setMax(e.target.value)} />
          <button className="btn btn-ghost btn-sm" type="submit">
            Применить
          </button>
        </div>
        <div className="toolbar-right">
          {data && <span className="muted">Найдено: {data.total}</span>}
          <select value={sort} onChange={(e) => update({ sort: e.target.value })}>
            <option value="newest">Сначала новые</option>
            <option value="oldest">Сначала старые</option>
            <option value="price_asc">Сначала дешёвые</option>
            <option value="price_desc">Сначала дорогие</option>
          </select>
        </div>
      </form>

      {error && <div className="alert">{error}</div>}
      {loading && !data && <Loading />}
      {data && (
        <div className={loading ? 'loading' : ''}>
          <ProductGrid
            items={data.items}
            emptyTitle="Котик всё обыскал. Пусто."
            empty="Попробуйте другой запрос или ослабьте фильтры — мы не осуждаем."
          />
          <Pagination page={data.page} totalPages={data.total_pages} onChange={(p) => update({ page: String(p) })} />
        </div>
      )}
    </>
  );
}
