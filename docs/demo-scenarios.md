# Демонстрационные сценарии

## Описание системы

Система представляет собой микросервисную архитектуру для управления каталогом щенков с возможностью бронирования и оплаты. Реализована в рамках лабораторной работы №4.

### Реализованные сервисы

| Сервис                   | Порт | Назначение                                 |
| ------------------------ | ---- | ------------------------------------------ |
| **api-gateway**          | 8080 | Единая точка входа, маршрутизация запросов |
| **catalog-service**      | 8081 | Управление каталогом щенков                |
| **sales-service**        | 8082 | Бронирование щенков, оркестрация саги      |
| **payment-service**      | 8083 | Обработка платежей                         |
| **notification-service** | 8084 | Отправка уведомлений (SMS/Email)           |

### Стек технологий

- **Язык:** Go 1.21
- **HTTP-роутер:** Gorilla Mux
- **Брокер сообщений:** NATS (реальный, запущен в Docker)
- **Хранилища:** in-memory (для каждого сервиса своё изолированное хранилище на базе `sync.RWMutex`)
- **Контейнеризация:** Docker + docker-compose
- **Тестирование:** Postman-коллекция с автотестами

---

## Сценарий 1: Happy Path (Успешная покупка щенка)

### Описание

Клиент выбирает щенка из каталога, бронирует его, оплачивает и получает подтверждение. Сценарий затрагивает все 4 бизнес-сервиса и демонстрирует синхронные и асинхронные взаимодействия.

### Пошаговое выполнение

#### Шаг 1.1: Клиент просматривает каталог

**Запрос:**

```http
GET http://localhost:8080/api/v1/puppies?status=AVAILABLE
```

**Ожидаемый ответ (200 OK):**

```json
{
  "content": [
    {
      "id": "1",
      "breed": "Корги",
      "litterId": "1",
      "status": "AVAILABLE",
      "price": 50000,
      "photoUrl": "https://minio.example.com/puppies/123e.jpg"
    },
    {
      "id": "2",
      "breed": "Лабрадор",
      "litterId": "2",
      "status": "AVAILABLE",
      "price": 70000,
      "photoUrl": "https://minio.example.com/puppies/223e.jpg"
    }
  ],
  "page": 0,
  "size": 20,
  "totalElements": 2,
  "totalPages": 1
}
```

**Что происходит:**

- Запрос проходит через API Gateway (порт 8080)
- Gateway маршрутизирует запрос в `catalog-service` (порт 8081)
- `catalog-service` возвращает список доступных щенков из своего in-memory хранилища

**Взаимодействие:** Синхронное (REST)

---

#### Шаг 1.2: Клиент создаёт бронь

**Запрос:**

```http
POST http://localhost:8080/api/v1/reservations
Content-Type: application/json
Idempotency-Key: happy-path-550e8400-e29b-41d4-a716-446655440000

{
  "puppyId": "1"
}
```

**Ожидаемый ответ (201 Created):**

```json
{
  "id": "b7e88473-1cf8-4586-8864-822864c62c6e",
  "puppyId": "1",
  "status": "PENDING_PAYMENT",
  "paymentUrl": "https://pay.example.com/checkout/972f7383-be81-4a0b-bdf4-64ccc7dab23e",
  "expiresAt": "2026-12-05T11:38:48.03515413Z",
  "createdAt": "2026-12-05T11:23:48.035154506Z"
}
```

**Что происходит внутри (цепочка вызовов):**

1. **API Gateway** получает запрос и проксирует его в `sales-service`
2. **sales-service** выполняет **синхронный вызов** в `catalog-service`:
   - `GET /internal/v1/puppies/1`
   - Проверяет, что щенок существует и имеет статус `AVAILABLE`
3. **sales-service** выполняет **синхронный вызов** в `catalog-service`:
   - `PATCH /internal/v1/puppies/1/status`
   - Меняет статус щенка на `RESERVED`
4. **sales-service** выполняет **синхронный вызов** в `payment-service`:
   - `POST /internal/v1/payments`
   - Создаёт инвойс на оплату (50000 RUB)
5. **sales-service** сохраняет бронь в своём хранилище со статусом `PENDING_PAYMENT`
6. **sales-service** публикует **асинхронное событие** в NATS:
   - Топик: `sales-events`
   - Событие: `puppy.reserved`
   - Payload: `{reservationId, puppyId, clientId, amount, currency}`
7. **notification-service** (подписчик) получает событие из NATS и имитирует отправку SMS клиенту

**Взаимодействия:**

- Синхронные (REST): sales → catalog (проверка), sales → catalog (резервирование), sales → payment (создание инвойса)
- Асинхронное (NATS): sales → notification (уведомление о брони)

---

#### Шаг 1.3: Ожидание обработки платежа (2 секунды)

В это время `payment-service` имитирует задержку платёжного шлюза (через `time.Sleep(2 * time.Second)` в горутине).

---

#### Шаг 1.4: Платёж успешно завершён

**Что происходит:**

1. **payment-service** публикует **асинхронное событие** в NATS:
   - Топик: `payment-events`
   - Событие: `payment.completed`
   - Payload: `{paymentId, reservationId, amount, currency}`
2. **sales-service** (подписчик) получает событие из NATS
3. **sales-service** обновляет статус брони на `CONFIRMED`
4. **sales-service** выполняет **синхронный вызов** в `catalog-service`:
   - `PATCH /internal/v1/puppies/1/status`
   - Меняет статус щенка на `SOLD`

**Взаимодействия:**

- Асинхронное (NATS): payment → sales (уведомление об успешной оплате)
- Синхронное (REST): sales → catalog (пометка щенка как проданного)

---

#### Шаг 1.5: Проверка финального состояния

**Запрос 1: Проверка статуса щенка**

```http
GET http://localhost:8080/api/v1/puppies/1
```

**Ожидаемый ответ (200 OK):**

```json
{
  "id": "1",
  "breed": "Корги",
  "litterId": "1",
  "status": "SOLD",
  "price": 50000,
  "photoUrl": "https://minio.example.com/puppies/123e.jpg"
}
```

**Запрос 2: Проверка статуса брони**

```http
GET http://localhost:8080/api/v1/reservations/b7e88473-1cf8-4586-8864-822864c62c6e
```

**Ожидаемый ответ (200 OK):**

```json
{
  "id": "b7e88473-1cf8-4586-8864-822864c62c6e",
  "puppyId": "1",
  "status": "CONFIRMED",
  "paymentUrl": "https://pay.example.com/checkout/...",
  "expiresAt": "2026-12-05T11:38:48.03515413Z",
  "createdAt": "2026-12-05T11:23:48.035154506Z"
}
```

**Запрос 3: Проверка отправленных уведомлений**

```http
GET http://localhost:8080/api/v1/notifications?clientId=client-123
```

**Ожидаемый ответ (200 OK):**

```json
{
  "content": [
    {
      "id": "notif-uuid-1",
      "channel": "SMS",
      "recipient": "+79000000000",
      "templateCode": "PUPPY_RESERVED",
      "status": "SENT",
      "createdAt": "2026-12-05T11:23:48Z"
    }
  ],
  "page": 0,
  "size": 20,
  "totalElements": 1
}
```

---

### Итог сценария Happy Path

✅ Щенок успешно забронирован и продан  
✅ Бронь перешла в статус `CONFIRMED`  
✅ Клиент получил SMS-уведомление  
✅ Задействованы все 4 бизнес-сервиса  
✅ Реализованы 4 синхронных вызова (REST) и 2 асинхронных события (NATS)

**Логи в терминале:**

```
payment-service-1       | 2026/12/05 12:21:27 [broker] connected to nats://nats:4222
payment-service-1       | 2026/12/05 12:21:27 [payment] listening on :8083
notification-service-1  | 2026/12/05 12:21:27 [broker] connected to nats://nats:4222
notification-service-1  | 2026/12/05 12:21:27 [notification] listening on :8084
sales-service-1         | 2026/12/05 12:21:27 [broker] connected to nats://nats:4222
sales-service-1         | 2026/12/05 12:21:27 [sales] listening on :8082
api-gateway-1           | 2026/12/05 12:21:28 [GATEWAY] Listening on :8080
api-gateway-1           | 2026/12/05 12:21:39 [Gateway] GET /api/v1/puppies
api-gateway-1           | 2026/12/05 12:21:39 [GATEWAY] Proxying GET /api/v1/puppies -> http://catalog-service:8081
catalog-service-1       | 2026/12/05 12:21:39 [CATALOG] GET /api/v1/puppies
api-gateway-1           | 2026/12/05 12:21:44 [Gateway] GET /api/v1/puppies/1
api-gateway-1           | 2026/12/05 12:21:44 [GATEWAY] Proxying GET /api/v1/puppies/1 -> http://catalog-service:8081
catalog-service-1       | 2026/12/05 12:21:44 [CATALOG] GET /api/v1/puppies/1
api-gateway-1           | 2026/12/05 12:21:48 [Gateway] POST /api/v1/reservations
api-gateway-1           | 2026/12/05 12:21:48 [GATEWAY] Proxying POST /api/v1/reservations -> http://sales-service:8082
sales-service-1         | 2026/12/05 12:21:48 [SALES] POST /api/v1/reservations
catalog-service-1       | 2026/12/05 12:21:48 [CATALOG] GET /internal/v1/puppies/1
payment-service-1       | 2026/12/05 12:21:48 [PAYMENT] POST /internal/v1/payments
notification-service-1  | 2026/12/05 12:21:48 [broker] RECEIVE topic=sales-events eventType=puppy.reserved eventId=b5929f99-b38c-4f4a-8acd-c4553644aa29
sales-service-1         | 2026/12/05 12:21:48 [broker] PUBLISH topic=sales-events eventType=puppy.reserved eventId=b5929f99-b38c-4f4a-8acd-c4553644aa29
catalog-service-1       | 2026/12/05 12:21:48 [CATALOG] PATCH /internal/v1/puppies/1/status
notification-service-1  | 2026/12/05 12:21:48 [notification] puppy.reserved -> send SMS to client client-123
sales-service-1         | 2026/12/05 12:21:52 [broker] RECEIVE topic=payment-events eventType=payment.completed eventId=5d444ec4-3209-4180-a5bd-ee78d28bbe2d
sales-service-1         | 2026/12/05 12:21:52 [sales] reservation 199700da-75f6-4d33-a347-4c7f0192f77c confirmed, puppy 1 -> SOLD
payment-service-1       | 2026/12/05 12:21:52 [broker] PUBLISH topic=payment-events eventType=payment.completed eventId=5d444ec4-3209-4180-a5bd-ee78d28bbe2d
catalog-service-1       | 2026/12/05 12:21:52 [CATALOG] PATCH /internal/v1/puppies/1/status
api-gateway-1           | 2026/12/05 12:21:53 [Gateway] GET /api/v1/puppies/1
api-gateway-1           | 2026/12/05 12:21:53 [GATEWAY] Proxying GET /api/v1/puppies/1 -> http://catalog-service:8081
catalog-service-1       | 2026/12/05 12:21:53 [CATALOG] GET /api/v1/puppies/1
sales-service-1         | 2026/12/05 12:21:57 [SALES] GET /api/v1/reservations/199700da-75f6-4d33-a347-4c7f0192f77c
api-gateway-1           | 2026/12/05 12:21:57 [Gateway] GET /api/v1/reservations/199700da-75f6-4d33-a347-4c7f0192f77c
api-gateway-1           | 2026/12/05 12:21:57 [GATEWAY] Proxying GET /api/v1/reservations/199700da-75f6-4d33-a347-4c7f0192f77c -> http://sales-service:8082
api-gateway-1           | 2026/12/05 12:22:02 [Gateway] GET /api/v1/notifications
api-gateway-1           | 2026/12/05 12:22:02 [GATEWAY] Proxying GET /api/v1/notifications -> http://notification-service:8084
notification-service-1  | 2026/12/05 12:22:02 [NOTICE] GET /api/v1/notifications
```

---

## Сценарий 2: Сбой оплаты с компенсацией (Сага)

### Описание

Клиент создаёт бронь, но оплата не проходит (имитация отказа платёжного шлюза). Система автоматически выполняет компенсирующие действия: отменяет бронь и возвращает щенка в каталог.

> для имитации сбоя в теле запроса на создание брони передаётся поле `"simulateStatus": "failed"`. Это поле передаётся через всю цепочку (client → sales → payment) и заставляет `payment-service` опубликовать событие `payment.failed` вместо `payment.completed`.

### Пошаговое выполнение

#### Шаг 2.1: Клиент создаёт бронь с имитацией отказа оплаты

**Запрос:**

```http
POST http://localhost:8080/api/v1/reservations
Content-Type: application/json
Idempotency-Key: fail-path-550e8400-e29b-41d4-a716-446655440001

{
  "puppyId": "2",
  "simulateStatus": "failed"
}
```

**Ожидаемый ответ (201 Created):**

```json
{
  "id": "dd640a67-d856-4a46-95c2-c243561a9138",
  "puppyId": "2",
  "status": "PENDING_PAYMENT",
  "paymentUrl": "https://pay.example.com/checkout/...",
  "expiresAt": "2026-12-05T11:46:12.337355802Z",
  "createdAt": "2026-12-05T11:31:12.337356234Z"
}
```

**Что происходит:**

- `sales-service` получает флаг `simulateStatus: "failed"` и передаёт его в `payment-service`
- Бронь создаётся, щенок резервируется (статус `RESERVED`)
- Инвойс создаётся со статусом `PENDING`

---

#### Шаг 2.2: Ожидание обработки платежа (2 секунды)

В это время `payment-service` имитирует отказ платежа.

---

#### Шаг 2.3: Платёж отклонён, запускается компенсация

**Что происходит:**

1. **payment-service** публикует **асинхронное событие** в NATS:
   - Топик: `payment-events`
   - Событие: `payment.failed`
   - Payload: `{paymentId, reservationId, reason: "card_declined"}`
2. **sales-service** (подписчик) получает событие из NATS
3. **sales-service** выполняет **компенсирующие действия**:
   - Обновляет статус брони на `CANCELLED`
   - Выполняет **синхронный вызов** в `catalog-service`:
     - `PATCH /internal/v1/puppies/2/status`
     - Возвращает щенка в статус `AVAILABLE`
4. **sales-service** публикует **асинхронное событие** в NATS:
   - Топик: `sales-events`
   - Событие: `puppy.expired`
5. **notification-service** получает событие и имитирует отправку Email об отмене

**Взаимодействия:**

- Асинхронное (NATS): payment → sales (уведомление об отказе)
- Синхронное (REST): sales → catalog (компенсирующее действие: возврат щенка)
- Асинхронное (NATS): sales → notification (уведомление об отмене)

---

#### Шаг 2.4: Проверка компенсирующих действий

**Запрос 1: Проверка статуса щенка**

```http
GET http://localhost:8080/api/v1/puppies/2
```

**Ожидаемый ответ (200 OK):**

```json
{
  "id": "2",
  "breed": "Лабрадор",
  "litterId": "2",
  "status": "AVAILABLE",
  "price": 70000,
  "photoUrl": "https://minio.example.com/puppies/223e.jpg"
}
```

✅ Щенок вернулся в каталог и снова доступен для бронирования

**Запрос 2: Проверка статуса брони**

```http
GET http://localhost:8080/api/v1/reservations/dd640a67-d856-4a46-95c2-c243561a9138
```

**Ожидаемый ответ (200 OK):**

```json
{
  "id": "dd640a67-d856-4a46-95c2-c243561a9138",
  "puppyId": "2",
  "status": "CANCELLED",
  "paymentUrl": "https://pay.example.com/checkout/...",
  "expiresAt": "2026-12-05T11:46:12.337355802Z",
  "createdAt": "2026-12-05T11:31:12.337356234Z"
}
```

✅ Бронь отменена

**Запрос 3: Проверка уведомлений**

```http
GET http://localhost:8080/api/v1/notifications?clientId=client-123
```

**Ожидаемый ответ (200 OK):**

```json
{
  "content": [
    {
      "id": "notif-uuid-2",
      "channel": "EMAIL",
      "recipient": "client@example.com",
      "templateCode": "RESERVATION_CANCELLED",
      "status": "SENT",
      "createdAt": "2026-12-05T11:33:12Z"
    }
  ],
  "page": 0,
  "size": 20,
  "totalElements": 1
}
```

✅ Клиент получил Email об отмене брони

---

### Итог сценария со сбоем

✅ Система корректно обработала сбой оплаты  
✅ Выполнены компенсирующие действия: бронь отменена, щенок возвращён в каталог  
✅ Клиент получил уведомление об отмене  
✅ Реализован паттерн Сага с автоматической компенсацией

---

**Логи в терминале:**

```
api-gateway-1           | 2026/12/05 12:26:11 [Gateway] POST /api/v1/reservations
api-gateway-1           | 2026/12/05 12:26:11 [GATEWAY] Proxying POST /api/v1/reservations -> http://sales-service:8082
sales-service-1         | 2026/12/05 12:26:11 [SALES] POST /api/v1/reservations
catalog-service-1       | 2026/12/05 12:26:11 [CATALOG] GET /internal/v1/puppies/2
payment-service-1       | 2026/12/05 12:26:11 [PAYMENT] POST /internal/v1/payments
notification-service-1  | 2026/12/05 12:26:11 [broker] RECEIVE topic=sales-events eventType=puppy.reserved eventId=27c5b761-72e2-4f13-bec6-a242db7a144c
sales-service-1         | 2026/12/05 12:26:11 [broker] PUBLISH topic=sales-events eventType=puppy.reserved eventId=27c5b761-72e2-4f13-bec6-a242db7a144c
catalog-service-1       | 2026/12/05 12:26:11 [CATALOG] PATCH /internal/v1/puppies/2/status
notification-service-1  | 2026/12/05 12:26:11 [notification] puppy.reserved -> send SMS to client client-123
payment-service-1       | 2026/12/05 12:26:13 [broker] PUBLISH topic=payment-events eventType=payment.failed eventId=eb3bcdad-d1b9-48fe-ac1b-686283db154b
sales-service-1         | 2026/12/05 12:26:13 [broker] RECEIVE topic=payment-events eventType=payment.failed eventId=eb3bcdad-d1b9-48fe-ac1b-686283db154b
catalog-service-1       | 2026/12/05 12:26:13 [CATALOG] PATCH /internal/v1/puppies/2/status
notification-service-1  | 2026/12/05 12:26:13 [broker] RECEIVE topic=sales-events eventType=puppy.expired eventId=66443afc-0139-46f0-bdf8-1d4771d08dd7
sales-service-1         | 2026/12/05 12:26:13 [broker] PUBLISH topic=sales-events eventType=puppy.expired eventId=66443afc-0139-46f0-bdf8-1d4771d08dd7
notification-service-1  | 2026/12/05 12:26:13 [notification] puppy.expired -> send EMAIL for reservation fb14ec81-1c47-4536-bcbc-c1874a9d7fbf
sales-service-1         | 2026/12/05 12:26:13 [sales] reservation fb14ec81-1c47-4536-bcbc-c1874a9d7fbf cancelled (payment failed: card_declined), puppy 2 -> AVAILABLE
api-gateway-1           | 2026/12/05 12:26:20 [Gateway] GET /api/v1/puppies/2
api-gateway-1           | 2026/12/05 12:26:20 [GATEWAY] Proxying GET /api/v1/puppies/2 -> http://catalog-service:8081
catalog-service-1       | 2026/12/05 12:26:20 [CATALOG] GET /api/v1/puppies/2
sales-service-1         | 2026/12/05 12:26:28 [SALES] GET /api/v1/reservations/fb14ec81-1c47-4536-bcbc-c1874a9d7fbf
api-gateway-1           | 2026/12/05 12:26:28 [Gateway] GET /api/v1/reservations/fb14ec81-1c47-4536-bcbc-c1874a9d7fbf
api-gateway-1           | 2026/12/05 12:26:28 [GATEWAY] Proxying GET /api/v1/reservations/fb14ec81-1c47-4536-bcbc-c1874a9d7fbf -> http://sales-service:8082
api-gateway-1           | 2026/12/05 12:26:33 [Gateway] GET /api/v1/notifications
api-gateway-1           | 2026/12/05 12:26:33 [GATEWAY] Proxying GET /api/v1/notifications -> http://notification-service:8084
notification-service-1  | 2026/12/05 12:26:33 [NOTICE] GET /api/v1/notifications
```

## Сценарий 3: Идемпотентность

### Описание

Демонстрация защиты от повторных запросов. При повторной отправке запроса с тем же `Idempotency-Key` система возвращает уже созданный ресурс, а не создаёт дубликат.

### Пошаговое выполнение

#### Шаг 3.1: Первый запрос с Idempotency-Key

**Запрос:**

```http
POST http://localhost:8080/api/v1/reservations
Content-Type: application/json
Idempotency-Key: idem-test-550e8400-e29b-41d4-a716-446655440002

{
  "puppyId": "1"
}
```

**Ожидаемый ответ (201 Created):**

```json
{
  "id": "first-reservation-id",
  "puppyId": "1",
  "status": "PENDING_PAYMENT",
  ...
}
```

#### Шаг 3.2: Повторный запрос с ТЕМ ЖЕ ключом

**Запрос:** (идентичный предыдущему)

```http
POST http://localhost:8080/api/v1/reservations
Content-Type: application/json
Idempotency-Key: idem-test-550e8400-e29b-41d4-a716-446655440002

{
  "puppyId": "1"
}
```

**Ожидаемый ответ (200 OK — не 201!):**

```json
{
  "id": "first-reservation-id",  // ← Тот же ID, что и в первом запросе
  "puppyId": "1",
  "status": "PENDING_PAYMENT",
  ...
}
```

дубликат не создан, вернулась существующая бронь

#### Шаг 3.3: Запрос БЕЗ Idempotency-Key

**Запрос:**

```http
POST http://localhost:8080/api/v1/reservations
Content-Type: application/json

{
  "puppyId": "1"
}
```

**Ожидаемый ответ (400 Bad Request):**

```json
{
  "type": "https://example.com/errors/Bad Request",
  "title": "Bad Request",
  "status": 400,
  "detail": "Idempotency-Key header is required"
}
```

Валидация обязательного заголовка работает

---

## Сценарий 4: Единая модель ошибок (RFC 7807)

### Описание

Все сервисы возвращают ошибки в едином формате Problem Details (RFC 7807) с заголовком `Content-Type: application/problem+json`.

### Примеры

#### 4.1. Ошибка 404: несуществующий щенок

**Запрос:**

```http
GET http://localhost:8080/api/v1/puppies/00000000-0000-0000-0000-000000000000
```

**Ожидаемый ответ (404 Not Found):**

```json
{
  "type": "https://example.com/errors/Not Found",
  "title": "Not Found",
  "status": 404,
  "detail": "Puppy not found"
}
```

#### 4.2. Ошибка 409: недопустимый переход статуса

**Запрос:**

```http
PATCH http://localhost:8081/internal/v1/puppies/1/status
Content-Type: application/json

{
  "status": "AVAILABLE"
}
```

_(Контекст: щенок с ID=1 уже имеет статус SOLD, перевод обратно в AVAILABLE запрещён бизнес-правилами)_

**Ожидаемый ответ (409 Conflict):**

```json
{
  "type": "https://example.com/errors/Conflict",
  "title": "Conflict",
  "status": 409,
  "detail": "Invalid status transition"
}
```

---

## Что реализовано реально, а что замоковано

### Реально реализовано

- ✅ Все 5 сервисов (4 бизнес-сервиса + API Gateway)
- ✅ Брокер сообщений NATS (запущен в Docker)
- ✅ Синхронные HTTP-вызовы между сервисами (REST)
- ✅ Асинхронные события через NATS
- ✅ API Gateway с маршрутизацией на базе `httputil.ReverseProxy`
- ✅ Идемпотентность через заголовок `Idempotency-Key`
- ✅ Единая модель ошибок RFC 7807 (Problem Details)
- ✅ In-memory хранилища для каждого сервиса (изолированные)
- ✅ Сквозное логирование всех запросов

### Замокано (для упрощения демонстрации)

- 🔶 **Платёжный шлюз:** имитируется через `time.Sleep(2 * time.Second)` в горутине.
- 🔶 **Отправка SMS/Email:** имитируется через логирование и запись в in-memory хранилище.
- 🔶 **Хранилища данных:** in-memory (`map` с мьютексами).
- 🔶 **Аутентификация:** замокана (клиент всегда `client-123`).

---

## Инструкция по запуску и проверке

### Запуск системы

```bash
# Перейти в корень проекта
cd microservices-lab

# Запустить все сервисы
docker-compose up --build

# Дождаться появления логов:
# [gateway] listening on :8080
# [catalog] listening on :8081
# [sales] listening on :8082
# [payment] listening on :8083
# [notification] listening on :8084
# [broker] connected to nats://nats:4222
```

### Проверка сценариев

**Вариант 1: Через Postman (рекомендуется)**

1. Импортировать коллекцию из `postman/microservices-lab.postman_collection.json`
2. Импортировать окружение из `postman/microservices-lab.postman_environment.json`
3. Выполнить папку " Сценарий 1: Happy Path"
4. Выполнить папку " Сценарий 2: Сбой оплаты (сага с компенсацией)"
5. Выполнить папку " Сценарий 3: Идемпотентность"
6. Выполнить папку " Сценарий 4: Единая модель ошибок"

**Вариант 2: Через curl**
См. пошаговые инструкции в разделах "Сценарий 1" и "Сценарий 2" выше.

### Просмотр логов

```bash
# Логи всех сервисов в реальном времени
docker-compose logs -f

# Логи конкретного сервиса
docker-compose logs -f sales-service

# Логи с временными метками
docker-compose logs -f -t
```

### Мониторинг NATS

```bash
# Статистика сервера
curl http://localhost:8222/varz

# Активные подключения
curl http://localhost:8222/connz
```

---

## Заключение

Реализованная система полностью соответствует требованиям лабораторной работы №4:

- Реализованы 4 бизнес-сервиса с собственными хранилищами
- Реализованы 4 синхронных взаимодействия через REST
- Реализованы 4 асинхронных взаимодействия через реальный брокер NATS
- Реализован сквозной сценарий с обработкой сбоев (паттерн Сага с компенсирующими действиями)
- Все клиентские запросы проходят через API Gateway
- Реализована идемпотентность и единая модель ошибок RFC 7807
