# Неделя 07: Знакомство с gRPC

## Обзор

На этой неделе мы изучили gRPC — фреймворк от Google для удаленного вызова процедур (RPC). В отличие от REST API, gRPC использует Protocol Buffers (protobuf) для сериализации данных и HTTP/2 для транспорта, что обеспечивает:

- **Высокую производительность** — бинарный протокол компактнее JSON
- **Строгую типизацию** — контракты описываются в `.proto` файлах
- **Автоматическую генерацию кода** — сервер и клиент генерируются из контракта
- **Поддержку разных языков** — один контракт, клиенты на любом языке

## Архитектура

### Компоненты

1. **Protocol Buffer контракт** (`proto/orders/v1/service.proto`)
   - Описывает сервис `OrdersService` с методами CRUD
   - Определяет сообщения (message) для запросов и ответов
   - Поле `priority` (int) как дополнительное поле заказа

2. **Сгенерированный код** (`proto/orders/v1/*.pb.go`)
   - `service.pb.go` — структуры сообщений
   - `service_grpc.pb.go` — интерфейсы сервера и клиента

3. **gRPC Сервер** (`internal/grpcserver/orders_server.go`)
   - Реализует методы сервиса OrdersService
   - Unary RPC — один запрос, один ответ

4. **Модель и репозиторий**
   - `internal/models/order.go` — модель заказа
   - `internal/repository/order_repo.go` — хранение в памяти
   - `internal/service/order_service.go` — бизнес-логика

## Структура proto файла

```protobuf
syntax = "proto3";

package orders.v1;

option go_package = "basic-service-for-training/proto/orders/v1;orderv1";

message Order {
  int32 id = 1;
  string customer = 2;
  string product = 3;
  int32 quantity = 4;
  int32 priority = 5;
}

service OrdersService {
  rpc GetOrder(GetOrderRequest) returns (OrderResponse);
  rpc GetAllOrders(GetAllOrdersRequest) returns (OrdersListResponse);
  rpc CreateOrder(CreateOrderRequest) returns (OrderResponse);
  rpc UpdateOrder(UpdateOrderRequest) returns (OrderResponse);
  rpc DeleteOrder(DeleteOrderRequest) returns (OrdersListResponse);
}
```

## Запуск приложения

### Вариант 1: Используя Make
```bash
make run
```

### Вариант 2: Используя Docker
```bash
docker-compose up
```

### Вариант 3: Собрать и запустить
```bash
make build
./orders-grpc-service
```

gRPC сервер запустится на порту **8262**.

## Тестирование с помощью gRPC клиент

### Установка grpcurl (опционально)
```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```

### Получить все заказы
```bash
grpcurl -plaintext -d '{}' localhost:8262 orders.v1.OrdersService/GetAllOrders
```

### Создать заказ
```bash
grpcurl -plaintext -d '{
  "customer": "Иван Петров",
  "product": "Ноутбук",
  "quantity": 1,
  "priority": 5
}' localhost:8262 orders.v1.OrdersService/CreateOrder
```

### Получить заказ по ID
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:8262 orders.v1.OrdersService/GetOrder
```

### Обновить заказ
```bash
grpcurl -plaintext -d '{
  "id": 1,
  "customer": "Иван Петров",
  "product": "Ноутбук Dell",
  "quantity": 2,
  "priority": 3
}' localhost:8262 orders.v1.OrdersService/UpdateOrder
```

### Удалить заказ
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:8262 orders.v1.OrdersService/DeleteOrder
```

## Ключевые возможности

- ✅ **Protocol Buffers** — строгая типизация контрактов
- ✅ **gRPC сервер** на порту 50051
- ✅ **Unary RPC** — один запрос, один ответ
- ✅ **CRUD операции** — создание, чтение, обновление, удаление
- ✅ **Поле priority** — дополнительное поле заказа
- ✅ **In-memory хранилище** — для разработки и тестирования
- ✅ **Graceful shutdown** — корректное завершение работы

## Технические детали

### Что такое Protocol Buffers?

Protocol Buffers (protobuf) — это механизм сериализации структурированных данных от Google:
- Данные описываются в `.proto` файлах
- Компилятор `protoc` генерирует код для разных языков
- Бинарный формат компактнее и быстрее JSON/XML

### Что такое gRPC?

gRPC — это высокопроизводительный фреймворк для RPC:
- Использует HTTP/2 для транспорта
- Protocol Buffers для сериализации
- Поддерживает 4 типа RPC:
  - **Unary** — один запрос, один ответ
  - **Server streaming** — один запрос, поток ответов
  - **Client streaming** — поток запросов, один ответ
  - **Bidirectional streaming** — потоки в обе стороны

### Генерация кода

```bash
# Установить плагины
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Сгенерировать код
make proto
```

## Структура файлов

```
basic-service-for-training/
├── cmd/main.go                              # Точка входа gRPC сервера
├── internal/
│   ├── config/config.go                     # Конфигурация (порт 50051)
│   ├── grpcserver/
│   │   └── orders_server.go                 # Реализация gRPC сервера
│   ├── models/
│   │   └── order.go                         # Модель заказа
│   ├── repository/
│   │   └── order_repo.go                    # Репозиторий
│   └── service/
│       └── order_service.go                 # Бизнес-логика
├── proto/
│   └── orders/v1/
│       ├── service.proto                    # Protobuf контракт
│       ├── service.pb.go                    # Сгенерированные сообщения
│       └── service_grpc.pb.go               # Сгенерированный gRPC код
├── docker-compose.yml                       # Docker конфигурация
├── Makefile                                # Команды сборки
└── go.mod                                  # Go зависимости
```

## Ответы на вопросы

**В: Чем gRPC лучше REST?**
О: gRPC быстрее (бинарный протокол, HTTP/2), имеет строгую типизацию (protobuf), автоматическую генерацию кода и поддержку разных языков. REST лучше подходит для публичных API и браузерных клиентов.

**В: Зачем нужен .proto файл?**
О: `.proto` файл — это контракт между сервером и клиентом. Из него генерируется код для обоих сторон, что гарантирует совместимость типов.

**В: Что такое Unary RPC?**
О: Unary RPC — это самый простой тип, где клиент отправляет один запрос и получает один ответ. Аналог обычного HTTP запроса.

**В: Как gRPC обеспечивает высокую производительность?**
О: 
- HTTP/2 с мультиплексированием потоков
- Бинарный формат Protobuf (компактнее JSON в 3-10 раз)
- Минимальные накладные расходы на сериализацию
- Поддержка keepalive соединений

## Информация о студенте

- **Группа**: 433
- **ID студента**: s06
- **Сервис**: orders-svc-s06
- **Порт**: 8262
- **Пакет**: orders.v1
- **Сервис**: OrdersService
