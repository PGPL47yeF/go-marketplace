import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, errorText, type ProductPage } from '../api';
import { Pagination, ProductGrid } from '../components';
import { BoxCat, LonelyHeart } from '../memes';

const PAGE_SIZE = 12;

export default function CollectionPage({ kind }: { kind: 'mine' | 'favorites' }) {
  const [page, setPage] = useState(1);
  const [data, setData] = useState<ProductPage | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    setPage(1);
  }, [kind]);

  useEffect(() => {
    const load = kind === 'mine' ? api.myProducts : api.favorites;
    load({ page, page_size: PAGE_SIZE })
      .then(setData)
      .catch((e) => setError(errorText(e)));
  }, [kind, page]);

  return (
    <>
      <div className="page-head">
        <h1>{kind === 'mine' ? 'Мои товары' : 'Избранное'}</h1>
        {kind === 'mine' && (
          <Link to="/products/new" className="btn btn-primary btn-sm">
            + Разместить товар
          </Link>
        )}
      </div>
      {error && <div className="alert">{error}</div>}
      {data && (
        <>
          {kind === 'mine' ? (
            <ProductGrid
              items={data.items}
              emptyArt={<BoxCat />}
              emptyTitle="Пока здесь только кот"
              empty={
                <>
                  И он не продаётся. <Link to="/products/new">Разместите что-нибудь</Link> — старый носок тоже считается.
                </>
              }
            />
          ) : (
            <ProductGrid
              items={data.items}
              emptyArt={<LonelyHeart />}
              emptyTitle="Сердечко скучает"
              empty="Жмите «♡ В избранное» на карточке товара — и ему станет легче."
            />
          )}
          <Pagination page={data.page} totalPages={data.total_pages} onChange={setPage} />
        </>
      )}
    </>
  );
}
