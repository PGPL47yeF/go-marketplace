import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { api, ApiError, errorText, type Category, type Product } from '../api';
import { useAuth } from '../auth';
import { FieldError } from '../components';

const MAX_FILE = 5 * 1024 * 1024;
const TYPES = ['image/jpeg', 'image/png', 'image/webp'];

export default function ProductFormPage() {
  const { id } = useParams();
  const editing = Boolean(id);
  const navigate = useNavigate();
  const { user } = useAuth();
  const fileInput = useRef<HTMLInputElement>(null);

  const [categories, setCategories] = useState<Category[]>([]);
  const [product, setProduct] = useState<Product | null>(null);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [price, setPrice] = useState('');
  const [categoryId, setCategoryId] = useState('');
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const [uploading, setUploading] = useState(false);

  useEffect(() => {
    api.categories().then(setCategories).catch(() => undefined);
  }, []);

  useEffect(() => {
    if (!id) return;
    api
      .product(Number(id))
      .then((p) => {
        setProduct(p);
        setTitle(p.title);
        setDescription(p.description);
        setPrice(String(p.price));
        setCategoryId(String(p.category.id));
      })
      .catch((e) => setError(errorText(e)));
  }, [id]);

  if (editing && product && user && product.seller.id !== user.id) {
    return <div className="alert">Редактировать можно только собственные товары.</div>;
  }

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError('');
    setNotice('');
    setFields({});
    const input = { title, description, price: Number(price), category_id: Number(categoryId) };
    try {
      if (editing && product) {
        setProduct(await api.updateProduct(product.id, input));
        setNotice('Изменения сохранены');
      } else {
        const created = await api.createProduct(input);
        navigate(`/products/${created.id}/edit`, { replace: true });
      }
    } catch (err) {
      setError(errorText(err));
      if (err instanceof ApiError) setFields(err.fields);
    } finally {
      setBusy(false);
    }
  };

  const upload = async (e: ChangeEvent<HTMLInputElement>) => {
    if (!product || !e.target.files) return;
    const files = Array.from(e.target.files);
    e.target.value = '';
    setError('');
    setUploading(true);
    let current = product;
    for (const file of files) {
      if (!TYPES.includes(file.type)) {
        setError(`${file.name}: допустимы только JPEG, PNG и WebP`);
        continue;
      }
      if (file.size > MAX_FILE) {
        setError(`${file.name}: файл больше 5 МБ`);
        continue;
      }
      try {
        const img = await api.uploadImage(current.id, file);
        current = { ...current, images: [...current.images, img] };
        setProduct(current);
      } catch (err) {
        const msg = err instanceof ApiError ? Object.values(err.fields)[0] ?? err.message : errorText(err);
        setError(`${file.name}: ${msg}`);
      }
    }
    setUploading(false);
  };

  const removeImage = async (imageId: number) => {
    if (!product) return;
    try {
      await api.deleteImage(product.id, imageId);
      setProduct({ ...product, images: product.images.filter((i) => i.id !== imageId) });
    } catch (err) {
      setError(errorText(err));
    }
  };

  return (
    <div className="form-page">
      <div className="page-head">
        <h1>{editing ? 'Редактирование' : 'Новое объявление'}</h1>
        {product && (
          <Link to={`/products/${product.id}`} className="btn btn-ghost btn-sm">
            Открыть карточку →
          </Link>
        )}
      </div>

      <form className="card form" onSubmit={submit}>
        <label>
          Название
          <input value={title} onChange={(e) => setTitle(e.target.value)} maxLength={200} required />
          <FieldError error={fields.title} />
        </label>
        <div className="row">
          <label>
            Цена, ₽
            <input type="number" min="0.01" step="0.01" value={price} onChange={(e) => setPrice(e.target.value)} required />
            <FieldError error={fields.price} />
          </label>
          <label>
            Категория
            <select value={categoryId} onChange={(e) => setCategoryId(e.target.value)} required>
              <option value="" disabled>
                Выберите…
              </option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
            <FieldError error={fields.category_id} />
          </label>
        </div>
        <label>
          Описание
          <textarea rows={6} value={description} onChange={(e) => setDescription(e.target.value)} maxLength={5000} />
          <FieldError error={fields.description} />
        </label>

        {error && <div className="alert">{error}</div>}
        {notice && <div className="notice">{notice}</div>}
        <button className="btn btn-primary" disabled={busy}>
          {editing ? 'Сохранить' : 'Создать и перейти к фото'}
        </button>
      </form>

      {editing && product && (
        <section className="card form">
          <div className="page-head">
            <h3>Фотографии</h3>
            <button className="btn btn-ghost btn-sm" disabled={uploading} onClick={() => fileInput.current?.click()}>
              {uploading ? 'Загрузка…' : '+ Добавить фото'}
            </button>
            <input ref={fileInput} type="file" accept={TYPES.join(',')} multiple hidden onChange={upload} />
          </div>
          <p className="muted small">JPEG, PNG или WebP до 5 МБ, не больше 10 фотографий.</p>
          {product.images.length === 0 ? (
            <div className="empty small">Пока нет фотографий</div>
          ) : (
            <div className="image-list">
              {product.images.map((img) => (
                <div key={img.id} className="image-item">
                  <img src={img.url} alt="" />
                  <button className="remove" title="Удалить" onClick={() => removeImage(img.id)}>
                    ×
                  </button>
                </div>
              ))}
            </div>
          )}
        </section>
      )}
    </div>
  );
}
