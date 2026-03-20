# GraphQL Client на Go

## Описание

GraphQL-клиент для работы с сервером задач (Task API).

## Структура

```
client.go — основной файл клиента
```

## Функции

### `BuildPayload(query, variables)` — создание payload

```go
func BuildPayload(query string, variables map[string]interface{}) map[string]interface{}
```

**Принимает:**
- `query` — текст GraphQL запроса
- `variables` — переменные запроса (опционально)

**Возвращает:**
- `map[string]interface{}` — словарь, готовый для отправки в JSON

**Пример:**
```go
payload := BuildPayload(
    `query { tasks { id name } }`,
    nil,
)
// Результат: {"query": "query { tasks { id name } }"}
```

### `NewGraphQLClient(endpoint)` — создание клиента

```go
func NewGraphQLClient(endpoint string) *GraphQLClient
```

**Пример:**
```go
client := NewGraphQLClient("http://localhost:8219/graphql")
```

### `Query(query, variables)` — выполнение Query

```go
func (c *GraphQLClient) Query(query string, variables map[string]interface{}) (map[string]interface{}, error)
```

**Пример:**
```go
data, err := client.Query(`{ tasks { id name completed } }`, nil)
```

### `Mutate(query, variables)` — выполнение Mutation

```go
func (c *GraphQLClient) Mutate(query string, variables map[string]interface{}) (map[string]interface{}, error)
```

**Пример:**
```go
data, err := client.Mutate(
    `mutation { createTask(input: { name: "Test" }) { id name } }`,
    nil,
)
```

## Запуск

```bash
# Запустить сервер (в одном терминале)
cd /home/dobormilov/Desktop/internet_technology/basic-service-for-training
./logs-service

# Запустить клиент (в другом терминале)
go run ./cmd/client/client.go
```

## Примеры запросов

### 1. Получить все задачи (Query)

```go
query := `
    query {
        tasks {
            id
            name
            completed
        }
    }
`
data, err := client.Query(query, nil)
```

### 2. Создать задачу (Mutation с переменными)

```go
query := `
    mutation CreateTask($input: CreateTaskInput!) {
        createTask(input: $input) {
            id
            name
            completed
        }
    }
`
variables := map[string]interface{}{
    "input": map[string]interface{}{
        "name":      "Learn GraphQL",
        "completed": "False",
    },
}
data, err := client.Mutate(query, variables)
```

### 3. Обновить задачу

```go
query := `
    mutation UpdateTask($id: ID!, $input: UpdateTaskInput!) {
        updateTask(id: $id, input: $input) {
            id
            name
            completed
        }
    }
`
variables := map[string]interface{}{
    "id": "1",
    "input": map[string]interface{}{
        "completed": "True",
    },
}
data, err := client.Mutate(query, variables)
```

### 4. Удалить задачу

```go
query := `
    mutation DeleteTask($id: ID!) {
        deleteTask(id: $id)
    }
`
variables := map[string]interface{}{"id": "1"}
data, err := client.Mutate(query, variables)
```

## Обработка ошибок

```go
data, err := client.Query(query, variables)
if err != nil {
    // Ошибки GraphQL (ошибки валидации, resolver'ов и т.д.)
    fmt.Printf("Error: %v\n", err)
    return
}

// Успех — данные в map
fmt.Printf("Data: %+v\n", data)
```

## Структуры данных

### GraphQLRequest

```go
type GraphQLRequest struct {
    Query     string                 `json:"query"`
    Variables map[string]interface{} `json:"variables,omitempty"`
}
```

### GraphQLResponse

```go
type GraphQLResponse struct {
    Data   json.RawMessage `json:"data,omitempty"`
    Errors []GraphQLError  `json:"errors,omitempty"`
}
```

### GraphQLError

```go
type GraphQLError struct {
    Message string        `json:"message"`
    Path    []interface{} `json:"path,omitempty"`
}
```

## Вывод результатов

Функция `PrintResponse` для красивого вывода:

```go
func PrintResponse(operation string, data map[string]interface{}, err error)
```

