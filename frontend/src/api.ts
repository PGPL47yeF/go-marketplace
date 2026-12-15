export interface User {
  id: number;
  email: string;
  created_at: string;
}

export interface Category {
  id: number;
  slug: string;
  name: string;
}

export interface ProductImage {
  id: number;
  url: string;
  content_type: string;
  size_bytes: number;
}

export interface Product {
  id: number;
  title: string;
  description: string;
  price: number;
  price_cents: number;
  category: Category;
  seller: { id: number; email: string };
  images: ProductImage[];
  is_favorite: boolean;
  created_at: string;
  updated_at: string;
}

export interface ProductPage {
  items: Product[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface ProductInput {
  title: string;
  description: string;
  price: number;
  category_id: number;
}

interface Tokens {
  access_token: string;
  refresh_token: string;
}

export class ApiError extends Error {
  status: number;
  code: string;
  fields: Record<string, string>;

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

const ACCESS_KEY = 'mp_access';
const REFRESH_KEY = 'mp_refresh';

export const tokens = {
  get access() {
    return localStorage.getItem(ACCESS_KEY);
  },
  get refresh() {
    return localStorage.getItem(REFRESH_KEY);
  },
  set(t: Tokens) {
    localStorage.setItem(ACCESS_KEY, t.access_token);
    localStorage.setItem(REFRESH_KEY, t.refresh_token);
  },
  clear() {
    localStorage.removeItem(ACCESS_KEY);
    localStorage.removeItem(REFRESH_KEY);
  },
};

/** Событие: refresh-токен больше не действует, пользователя нужно разлогинить. */
export const SESSION_EXPIRED = 'mp:session-expired';

let refreshing: Promise<boolean> | null = null;

// Обновляет пару токенов; параллельные запросы ждут один и тот же refresh.
function refreshTokens(): Promise<boolean> {
  if (!refreshing) {
    refreshing = (async () => {
      const refresh = tokens.refresh;
      if (!refresh) return false;
      const res = await fetch('/api/auth/refresh', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refresh }),
      });
      if (!res.ok) {
        tokens.clear();
        window.dispatchEvent(new Event(SESSION_EXPIRED));
        return false;
      }
      tokens.set(await res.json());
      return true;
    })().finally(() => {
      refreshing = null;
    });
  }
  return refreshing;
}

async function request<T>(method: string, path: string, body?: unknown, retry = true): Promise<T> {
  const headers: Record<string, string> = {};
  let payload: BodyInit | undefined;
  if (body instanceof FormData) {
    payload = body;
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    payload = JSON.stringify(body);
  }
  if (tokens.access) headers.Authorization = `Bearer ${tokens.access}`;

  const res = await fetch(`/api${path}`, { method, headers, body: payload });

  if (res.status === 401 && retry && tokens.refresh && !path.startsWith('/auth/')) {
    if (await refreshTokens()) return request<T>(method, path, body, false);
  }
  if (res.status === 204) return undefined as T;

  const data = await res.json().catch(() => null);
  if (!res.ok) {
    const err = data?.error ?? {};
    throw new ApiError(res.status, err.code ?? 'error', err.message ?? res.statusText, err.fields ?? {});
  }
  return data as T;
}

export interface SearchParams {
  q?: string;
  category_id?: string;
  min_price?: string;
  max_price?: string;
  sort?: string;
  page?: number;
  page_size?: number;
}

function query(params: SearchParams): string {
  const qs = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '' && v !== null) qs.set(k, String(v));
  });
  const s = qs.toString();
  return s ? `?${s}` : '';
}

export const api = {
  register: (email: string, password: string) =>
    request<Tokens & { user: User }>('POST', '/auth/register', { email, password }),
  login: (email: string, password: string) =>
    request<Tokens & { user: User }>('POST', '/auth/login', { email, password }),
  logout: (refresh_token: string) => request<void>('POST', '/auth/logout', { refresh_token }),
  me: () => request<User>('GET', '/me'),

  categories: () => request<Category[]>('GET', '/categories'),
  products: (p: SearchParams) => request<ProductPage>('GET', `/products${query(p)}`),
  myProducts: (p: SearchParams) => request<ProductPage>('GET', `/me/products${query(p)}`),
  favorites: (p: SearchParams) => request<ProductPage>('GET', `/me/favorites${query(p)}`),
  product: (id: number) => request<Product>('GET', `/products/${id}`),
  createProduct: (input: ProductInput) => request<Product>('POST', '/products', input),
  updateProduct: (id: number, input: ProductInput) => request<Product>('PUT', `/products/${id}`, input),
  deleteProduct: (id: number) => request<void>('DELETE', `/products/${id}`),

  uploadImage: (productId: number, file: File) => {
    const fd = new FormData();
    fd.append('image', file);
    return request<ProductImage>('POST', `/products/${productId}/images`, fd);
  },
  deleteImage: (productId: number, imageId: number) =>
    request<void>('DELETE', `/products/${productId}/images/${imageId}`),

  addFavorite: (id: number) => request<void>('PUT', `/products/${id}/favorite`),
  removeFavorite: (id: number) => request<void>('DELETE', `/products/${id}/favorite`),
};

export function formatPrice(price: number): string {
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 2 }).format(price);
}

export function errorText(err: unknown): string {
  if (err instanceof ApiError) return err.message;
  return 'Не удалось связаться с сервером';
}
