#!/usr/bin/env bash
# Сквозная проверка запущенного `docker compose up`: сайт, API, MinIO, Prometheus, Grafana, Loki.
# Использование: bash scripts/smoke.sh   (нужны curl и jq)
set -euo pipefail

WEB=${WEB:-http://localhost:3000}
API=${API:-http://localhost:8080}
PROM=${PROM:-http://localhost:9090}
GRAFANA=${GRAFANA:-http://localhost:3001}
LOKI=${LOKI:-http://localhost:3100}

ok()   { echo "  ✓ $*"; }
fail() { echo "  ✗ $*" >&2; exit 1; }

# check <описание> <команда...> — команда должна завершиться успешно.
check() {
  local what=$1; shift
  if "$@" >/dev/null 2>&1; then ok "$what"; else fail "$what"; fi
}

# eq <описание> <ожидаемое> <фактическое>
eq() {
  if [[ "$3" == "$2" ]]; then ok "$1"; else fail "$1: ожидали «$2», получили «$3»"; fi
}

# wait_for <описание> <секунды> <команда...>
wait_for() {
  local what=$1 timeout=$2; shift 2
  for ((i = 0; i < timeout; i += 3)); do
    if "$@" >/dev/null 2>&1; then ok "$what"; return 0; fi
    sleep 3
  done
  fail "$what (не дождались за ${timeout}s)"
}

status() { curl -s -o /dev/null -w '%{http_code}' "$@"; }
has_root() { curl -fsS "$1" | grep -q '<div id="root">'; }

echo "== Запуск сервисов"
wait_for "backend /readyz (PostgreSQL + MinIO)" 180 curl -fsS "$API/readyz"
wait_for "frontend проксирует API через nginx" 60 curl -fsS "$WEB/api/categories"
eq "категории созданы миграцией" 8 "$(curl -fsS "$WEB/api/categories" | jq length)"

echo "== Frontend"
check "главная страница" has_root "$WEB/"
check "SPA-роутинг (прямой заход на /products/123)" has_root "$WEB/products/123"

echo "== Авторизация"
EMAIL="smoke-$RANDOM$RANDOM@example.com"
REG=$(curl -fsS -X POST "$WEB/api/auth/register" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"password123\"}")
TOKEN=$(jq -r .access_token <<<"$REG")
check "регистрация выдаёт JWT" test "${#TOKEN}" -gt 20
eq "повторная регистрация → 409" 409 "$(status -X POST "$WEB/api/auth/register" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"password123\"}")"
eq "неверный пароль → 401" 401 "$(status -X POST "$WEB/api/auth/login" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"wrong-password\"}")"
eq "вход с верным паролем → 200" 200 "$(status -X POST "$WEB/api/auth/login" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"password123\"}")"
eq "/api/me возвращает пользователя" "$EMAIL" "$(curl -fsS "$WEB/api/me" -H "Authorization: Bearer $TOKEN" | jq -r .email)"

echo "== Товары"
eq "создание без токена → 401" 401 "$(status -X POST "$WEB/api/products" -H 'Content-Type: application/json' \
  -d '{"title":"xxx","price":1,"category_id":1}')"
eq "невалидный товар → 422" 422 "$(status -X POST "$WEB/api/products" -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"title":"","price":-1,"category_id":999}')"
TAG="smoke$RANDOM$RANDOM"
PRODUCT=$(curl -fsS -X POST "$WEB/api/products" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"title\":\"$TAG Мемный носок\",\"description\":\"один, левый\",\"price\":149.9,\"category_id\":2}")
PID=$(jq -r .id <<<"$PRODUCT")
eq "создание товара, цена в копейках" 14990 "$(jq -r .price_cents <<<"$PRODUCT")"
eq "поиск без учёта регистра + категория + цена" 1 \
  "$(curl -fsS "$WEB/api/products?q=${TAG^^}&category_id=2&max_price=200" | jq -r .total)"
eq "фильтр по цене отсекает товар" 0 \
  "$(curl -fsS "$WEB/api/products?q=$TAG&min_price=150" | jq -r .total)"

OTHER=$(curl -fsS -X POST "$WEB/api/auth/register" -H 'Content-Type: application/json' \
  -d "{\"email\":\"other-$EMAIL\",\"password\":\"password123\"}" | jq -r .access_token)
eq "редактирование чужого товара → 403" 403 "$(status -X PUT "$WEB/api/products/$PID" -H "Authorization: Bearer $OTHER" \
  -H 'Content-Type: application/json' -d '{"title":"чужое","price":1,"category_id":2}')"

echo "== Изображения (MinIO)"
TMP=$(mktemp -d)
base64 -d >"$TMP/pixel.png" <<<'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/iZk9HQAAAABJRU5ErkJggg=='
IMG=$(curl -fsS -X POST "$WEB/api/products/$PID/images" -H "Authorization: Bearer $TOKEN" -F "image=@$TMP/pixel.png")
URL=$(jq -r .url <<<"$IMG")
ok "загрузка фото → $URL"
eq "фото доступно браузеру напрямую из MinIO" image/png "$(curl -fsS -o /dev/null -w '%{content_type}' "$URL")"
echo 'not an image' >"$TMP/fake.png"
eq "не-картинка отклонена → 422" 422 "$(status -X POST "$WEB/api/products/$PID/images" \
  -H "Authorization: Bearer $TOKEN" -F "image=@$TMP/fake.png")"
eq "фото видно в карточке товара" 1 "$(curl -fsS "$WEB/api/products/$PID" | jq '.images | length')"

eq "удаление товара → 204" 204 "$(status -X DELETE "$WEB/api/products/$PID" -H "Authorization: Bearer $TOKEN")"
code=$(status "$URL")
# Без права листинга бакета S3/MinIO отвечает на отсутствующий объект 403, а не 404.
if [[ $code == 404 || $code == 403 ]]; then ok "фото удалено из MinIO вместе с товаром ($code)"; else fail "фото после удаления → $code"; fi
eq "товар удалён → 404" 404 "$(status "$WEB/api/products/$PID")"

echo "== Метрики и логи"
metrics_ok() { curl -fsS "$API/metrics" | grep -q '^marketplace_products_created_total [1-9]'; }
check "/metrics: бизнес-счётчики" metrics_ok
prom_up() { [[ $(curl -fsS "$PROM/api/v1/query?query=up%7Bjob%3D%22marketplace-backend%22%7D" | jq -r '.data.result[0].value[1]') == 1 ]]; }
wait_for "Prometheus собирает метрики backend" 90 prom_up
prom_http() { [[ $(curl -fsS "$PROM/api/v1/query?query=sum(http_requests_total)" | jq -r '.data.result | length') -ge 1 ]]; }
wait_for "в Prometheus есть http_requests_total" 60 prom_http
wait_for "Grafana запущена" 90 curl -fsS "$GRAFANA/api/health"
dashboard_ok() { curl -fsS -u admin:admin "$GRAFANA/api/dashboards/uid/marketplace" | jq -e '.dashboard.panels | length > 0'; }
wait_for "дашборд «Marketplace backend» загружен" 60 dashboard_ok
datasources_ok() { curl -fsS -u admin:admin "$GRAFANA/api/datasources" | jq -e 'map(.type) | (index("prometheus") != null and index("loki") != null)'; }
check "источники данных Prometheus и Loki" datasources_ok
loki_logs() {
  [[ $(curl -fsS -G "$LOKI/loki/api/v1/query_range" --data-urlencode 'query={service="backend"}' \
    --data-urlencode "start=$(($(date +%s) - 3600))000000000" | jq -r '.data.result | length') -ge 1 ]]
}
wait_for "логи backend доходят до Loki" 120 loki_logs

echo
echo "Все проверки пройдены ✅"
