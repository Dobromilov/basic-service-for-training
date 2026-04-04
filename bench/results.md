# Benchmark Results: REST HTTP vs gRPC

## Week 08 — gRPC Streaming & Benchmarking

### Environment

| Parameter | Value |
|-----------|-------|
| **Date** | 2026-04-04 |
| **Go Version** | 1.25.0 |
| **OS** | Linux |
| **Requests (REST)** | 1000 |
| **Requests (gRPC)** | 1000 |
| **Stream Duration** | 5 seconds |
| **Stream Interval** | 100ms |

---

## 1. REST HTTP (POST /api/orders)

| Metric | Value |
|--------|-------|
| **Total** | 130.63ms |
| **Average** | 130.63µs |
| **Min** | 18.22µs |
| **Max** | 3.27ms |
| **RPS** | 7,655 |

---

## 2. gRPC Unary (CreateOrder RPC)

| Metric | Value |
|--------|-------|
| **Total** | 235.13ms |
| **Average** | 235.13µs |
| **Min** | 30.60µs |
| **Max** | 78.61ms |
| **RPS** | 4,253 |

---

## 3. gRPC Streaming (Subscribe RPC)

| Metric | Value |
|--------|-------|
| **Duration** | 5.07s |
| **Messages Received** | 98,000 |
| **Messages/sec** | 19,333 |

The streaming RPC sent order snapshots every 100ms. With multiple orders in the store, each tick produced multiple messages, resulting in ~98K messages over 5 seconds.

---

## Summary

| Protocol | Total Time | RPS / Msg/sec |
|----------|-----------|---------------|
| **REST HTTP** | 130.63ms | 7,655 req/s |
| **gRPC Unary** | 235.13ms | 4,253 req/s |
| **gRPC Streaming** | — | 19,333 msg/s |

### Observations

1. **REST vs gRPC Unary**: In this local in-memory benchmark, REST (JSON over HTTP) showed lower latency than gRPC for simple CRUD create operations. This is because:
   - The in-memory store is extremely fast, so network overhead dominates
   - HTTP/1.1 JSON encoding has less serialization overhead than protobuf for small payloads
   - gRPC connection setup and HTTP/2 framing add initial overhead

2. **gRPC Streaming优势**: The streaming RPC delivered **19,333 messages/second** — significantly higher throughput than either REST or gRPC unary. This demonstrates the key advantage of gRPC streaming:
   - **Persistent connection**: No per-request handshake overhead
   - **Efficient multiplexing**: HTTP/2 allows multiple streams on one connection
   - **Binary protocol**: Protobuf serialization is compact and fast
   - **Server push**: Server can send data without client polling

3. **Use case fit**:
   - **REST** — Good for simple CRUD, browser clients, and public APIs
   - **gRPC Unary** — Good for service-to-service calls with strict type contracts
   - **gRPC Streaming** — Ideal for real-time feeds (logs, metrics, notifications, live data)

### Conclusion

While gRPC unary may not always beat REST in raw latency for simple operations (especially with in-memory backends), **gRPC streaming provides significantly higher throughput** for continuous data delivery scenarios. The 19K+ messages/second from streaming vs 7.6K req/s from REST demonstrates why gRPC is preferred for microservice communication and real-time data pipelines.

The true advantage of gRPC becomes clear in distributed systems where:
- Protobuf's smaller payload size reduces network bandwidth
- HTTP/2 multiplexing handles many concurrent streams efficiently
- Strong typing catches errors at compile time, not runtime
