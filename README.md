# Stream Analytics

Потоковый сервис для обработки и анализа метрик в режиме реального времени. Сервис принимает события, рассчитывает скользящее среднее, выявляет аномальные значения с помощью Z-score и сохраняет результаты анализа в Redis.

Проект демонстрирует использование Go для высоконагруженной обработки данных, контейнеризацию, оркестрацию в Kubernetes, автоматическое масштабирование и мониторинг.

## Возможности

- Приём метрик через REST API.
- Асинхронная обработка событий с использованием goroutines и channels.
- Расчёт скользящего среднего с размером окна 50 значений.
- Обнаружение аномалий с использованием Z-score.
- Сохранение результатов анализа в Redis.
- Сбор метрик приложения с помощью Prometheus.
- Визуализация показателей в Grafana.
- Контейнеризация приложения с помощью Docker.
- Развёртывание в Kubernetes.
- Автоматическое масштабирование приложения с помощью Horizontal Pod Autoscaler (HPA).
- Маршрутизация HTTP-запросов через Ingress.

## Технологический стек

| Компонент | Технология |
|---|---|
| Язык программирования | Go 1.26 |
| Хранение результатов | Redis 7 |
| Контейнеризация | Docker |
| Оркестрация | Kubernetes |
| Локальный кластер | Minikube |
| Мониторинг | Prometheus |
| Визуализация | Grafana |
| Автомасштабирование | Kubernetes HPA |
| Входящая маршрутизация | NGINX Ingress |
| Метрики приложения | Prometheus Client |

## Архитектура

Обработка данных организована следующим образом:

1. Клиент отправляет событие с метриками CPU и RPS через REST API.
2. API проверяет корректность входных данных и передаёт событие в очередь обработки.
3. Обработчик получает событие из канала и передаёт его аналитическому модулю.
4. Аналитический модуль рассчитывает скользящее среднее и Z-score.
5. При обнаружении аномалии соответствующий счётчик Prometheus увеличивается.
6. Результат анализа сохраняется в Redis.
7. Prometheus собирает метрики приложения, а Grafana отображает их на дашборде.

```text
                 Client
                   |
                   v
              NGINX Ingress
                   |
                   v
              Kubernetes
                   |
                   v
              Go REST API
                   |
                   v
             Event Channel
                   |
                   v
           Analytics Processor
                   |
                   v
              Analyzer
             /        \
            v          v
         Redis     Prometheus
                       |
                       v
                    Grafana
```

## Аналитика

### Скользящее среднее

Для анализа используется скользящее окно размером 50 последних значений.

Среднее значение рассчитывается по формуле:

\[
MA = \frac{1}{N}\sum_{i=1}^{N}x_i
\]

где:
- `N` — размер окна;
- `x` — значения метрики.

### Обнаружение аномалий

Для выявления аномальных значений используется Z-score:

\[
Z = \frac{x-\mu}{\sigma}
\]

где:
- `x` — текущее значение;
- `μ` — среднее значение окна;
- `σ` — стандартное отклонение.

Значение считается аномальным, если:

\[
|Z| > 2
\]

Проверка обнаружения аномалий активируется после накопления минимум 10 предыдущих значений.

## Структура проекта

```text
stream-analytics/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── analytics/
│   │   └── analyzer.go
│   ├── api/
│   │   └── handlers.go
│   ├── cache/
│   │   └── redis.go
│   └── processor/
│       └── processor.go
├── configs/
├── tests/
│   └── loadtest.go
├── k8s/
│   ├── app-deployment.yaml
│   ├── app-hpa.yaml
│   ├── app-service.yaml
│   ├── ingress.yaml
│   ├── redis-deployment.yaml
│   ├── redis-pvc.yaml
│   ├── redis-service.yaml
│   ├── prometheus-config.yaml
│   ├── prometheus-deployment.yaml
│   ├── prometheus-service.yaml
│   ├── grafana-deployment.yaml
│   └── grafana-service.yaml
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Запуск локально

### Требования

- Go 1.26 или новее.
- Docker.
- Kubernetes и Minikube — для запуска кластерной версии.

### Установка зависимостей

```bash
go mod download
```

### Запуск Redis

```bash
docker compose up -d redis
```

### Запуск приложения

В PowerShell:

```powershell
$env:REDIS_ADDR="localhost:6379"
go run ./cmd/server
```

После запуска API будет доступно на порту `8080`.

## Docker

Сборка образа:

```bash
docker build -t stream-analytics:v1 .
```

Для запуска контейнера приложения при работающем Redis:

```bash
docker run -d `
  --name stream-analytics `
  -p 8080:8080 `
  -e REDIS_ADDR=host.docker.internal:6379 `
  stream-analytics:v1
```

Остановка:

```bash
docker stop stream-analytics
```

## Kubernetes

Для локального развёртывания используется Minikube.

Запуск кластера:

```bash
minikube start
```

Загрузка Docker-образа в Minikube:

```bash
minikube image load stream-analytics:v1
```

Развёртывание Redis:

```bash
kubectl apply -f k8s/redis-pvc.yaml
kubectl apply -f k8s/redis-deployment.yaml
kubectl apply -f k8s/redis-service.yaml
```

Развёртывание приложения:

```bash
kubectl apply -f k8s/app-deployment.yaml
kubectl apply -f k8s/app-service.yaml
```

Развёртывание мониторинга:

```bash
kubectl apply -f k8s/prometheus-config.yaml
kubectl apply -f k8s/prometheus-deployment.yaml
kubectl apply -f k8s/prometheus-service.yaml

kubectl apply -f k8s/grafana-deployment.yaml
kubectl apply -f k8s/grafana-service.yaml
```

Включение Ingress и настройка маршрутизации:

```bash
minikube addons enable ingress
kubectl apply -f k8s/ingress.yaml
```

Включение Metrics Server и автомасштабирования:

```bash
minikube addons enable metrics-server
kubectl apply -f k8s/app-hpa.yaml
```

Проверка состояния ресурсов:

```bash
kubectl get pods
kubectl get services
kubectl get deployments
kubectl get hpa
kubectl get ingress
```

### Доступ к приложению

Для локальной проверки Ingress в Minikube можно использовать port-forward:

```bash
kubectl port-forward -n ingress-nginx svc/ingress-nginx-controller 8081:80
```

После запуска команды приложение доступно через `http://127.0.0.1:8081` с заголовком `Host: stream-analytics.local`.

## REST API

### POST `/metrics`

Принимает событие с метриками CPU и RPS.

Пример запроса:

```http
POST /metrics
Content-Type: application/json
```

```json
{
  "timestamp": "2026-12-04T13:50:00Z",
  "cpu": 45.5,
  "rps": 1200
}
```

Успешный ответ:

```http
HTTP/1.1 202 Accepted
```

### GET `/analyze`

Возвращает результаты анализа, сохранённые в Redis.

Пример:

```http
GET /analyze
```

Ответ содержит количество доступных результатов и массив объектов анализа.

### GET `/metrics/prometheus`

Возвращает метрики приложения в формате Prometheus.

Основные показатели:

| Метрика | Описание |
|---|---|
| `http_requests_total` | Количество HTTP-запросов |
| `http_request_duration_seconds` | Время обработки HTTP-запросов |
| `events_received_total` | Количество полученных событий |
| `events_accepted_total` | Количество принятых событий |
| `events_rejected_total` | Количество отклонённых событий |
| `anomalies_detected_total` | Количество обнаруженных аномалий |

## Мониторинг

Для мониторинга используются Prometheus и Grafana.

Prometheus собирает метрики приложения с endpoint `/metrics/prometheus`.

В Grafana настроен источник данных Prometheus и дашборд со следующими показателями:

- Количество принятых событий.
- Количество отклонённых событий.
- Количество обнаруженных аномалий.
- Скорость обработки HTTP-запросов.
- Среднее время обработки HTTP-запроса.

## Автоматическое масштабирование

Для автоматического масштабирования используется Horizontal Pod Autoscaler.

Настройки HPA:

| Параметр | Значение |
|---|---:|
| Минимальное количество Pod | 2 |
| Максимальное количество Pod | 5 |
| Целевое использование CPU | 70% |

При увеличении нагрузки Kubernetes автоматически увеличивает количество реплик приложения. После снижения нагрузки количество реплик постепенно уменьшается.

Проверка состояния HPA:

```bash
kubectl get hpa
kubectl describe hpa stream-analytics-hpa
```

## Нагрузочное тестирование

Для проверки производительности использовался собственный генератор нагрузки на Go (`tests/loadtest.go`).

Параметры тестирования:

- Целевая интенсивность: 1000 запросов в секунду.
- Продолжительность: 2 минуты.
- Количество параллельных отправителей: 200.

Результаты:

| Показатель | Результат |
|---|---:|
| Целевая интенсивность | 1000 RPS |
| Фактическая интенсивность | 990,63 RPS |
| Запланировано запросов | 118 879 |
| Успешно принято | 118 879 |
| Ошибок | 0 |
| P95 latency | 32,5 мс |

Во время нагрузочного тестирования HPA увеличил количество реплик приложения с 2 до 5. После завершения нагрузки количество реплик начало уменьшаться.

## Тестирование

Запуск модульных тестов:

```bash
go test ./...
```

Проверка кода:

```bash
go vet ./...
```

В проекте реализованы тесты для проверки:
- Расчёта скользящего среднего.
- Обнаружения аномальных значений.
- Отсутствия ложных срабатываний на стабильных данных.

## Результаты

В рамках проекта реализован и проверен прототип потокового аналитического сервиса.

Основные результаты:

- Реализована обработка событий с использованием конкурентных механизмов Go.
- Реализованы алгоритмы скользящего среднего и обнаружения аномалий.
- Интегрировано хранение результатов в Redis.
- Развёрнута кластерная инфраструктура Kubernetes.
- Подключены Prometheus и Grafana.
- Настроено автоматическое масштабирование приложения.
- Проведено нагрузочное тестирование с интенсивностью около 1000 RPS.
- В ходе тестирования все 118 879 запросов были успешно приняты, ошибок не зафиксировано.

---

**Stream Analytics** — учебный проект, демонстрирующий разработку потокового сервиса на Go и его развёртывание в контейнерной инфраструктуре с мониторингом и автоматическим масштабированием.