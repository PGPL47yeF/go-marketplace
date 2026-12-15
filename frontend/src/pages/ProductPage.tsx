import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { api, errorText, formatPrice, type Product } from '../api';
import { useAuth } from '../auth';
import { Loading, ProductMeme } from '../memes';

export default function ProductPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();
  const [product, setProduct] = useState<Product | null>(null);
  const [active, setActive] = useState(0);
  const [error, setError] = useState('');

  useEffect(() => {
    setError('');
    api
      .product(Number(id))
      .then((p) => {
        setProduct(p);
        setActive(0);
      })
      .catch((e) => setError(errorText(e)));
  }, [id, user]);

  if (error) return <div className="alert">{error}</div>;
  if (!product) return <Loading />;

  const isOwner = user?.id === product.seller.id;
  const image = product.images[active];

  const toggleFavorite = async () => {
    if (!user) {
      navigate('/login', { state: { from: `/products/${product.id}` } });
      return;
    }
    try {
      if (product.is_favorite) await api.removeFavorite(product.id);
      else await api.addFavorite(product.id);
      setProduct({ ...product, is_favorite: !product.is_favorite });
    } catch (e) {
      setError(errorText(e));
    }
  };

  const remove = async () => {
    if (!confirm('Удалить товар вместе со всеми фотографиями?')) return;
    try {
      await api.deleteProduct(product.id);
      navigate('/my');
    } catch (e) {
      setError(errorText(e));
    }
  };

  return (
    <div className="product-page">
      <div className="gallery card">
        <div className="gallery-main">
          {image ? <img src={image.url} alt={product.title} /> : <ProductMeme category={product.category.slug} />}
        </div>
        {product.images.length > 1 && (
          <div className="thumbs">
            {product.images.map((img, i) => (
              <button key={img.id} className={`thumb ${i === active ? 'active' : ''}`} onClick={() => setActive(i)}>
                <img src={img.url} alt="" />
              </button>
            ))}
          </div>
        )}
      </div>

      <div className="product-info card">
        <Link to={`/?category_id=${product.category.id}`} className="chip">
          {product.category.name}
        </Link>
        <h1>{product.title}</h1>
        <div className="price-big">{formatPrice(product.price)}</div>

        <div className="actions">
          {isOwner ? (
            <>
              <Link to={`/products/${product.id}/edit`} className="btn btn-primary">
                Редактировать
              </Link>
              <button className="btn btn-danger" onClick={remove}>
                Удалить
              </button>
            </>
          ) : (
            <button className={`btn ${product.is_favorite ? 'btn-primary' : 'btn-ghost'}`} onClick={toggleFavorite}>
              {product.is_favorite ? '♥ В избранном' : '♡ В избранное'}
            </button>
          )}
        </div>

        <h3>Описание</h3>
        <p className="description">{product.description || <span className="muted">Продавец не добавил описание.</span>}</p>

        <div className="seller">
          <div className="avatar">{product.seller.email[0]?.toUpperCase()}</div>
          <div>
            <div className="muted small">Продавец</div>
            <div>{product.seller.email}</div>
          </div>
        </div>
        <div className="muted small">Опубликовано {new Date(product.created_at).toLocaleDateString('ru-RU')}</div>
      </div>
    </div>
  );
}
