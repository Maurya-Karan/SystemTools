# URL Shortener

A lightweight, self-hosted URL shortener built with **Go (`net/http`)**, **SQLite (WAL mode)**, **Redis**, and **Hashids**. Designed for low-overhead local execution with graceful cache fallback and benchmarked under concurrent load.

---

## Architecture

```mermaid
flowchart LR
    A[Client] --> B[Go HTTP Server]
    B -->|Miss / Redis Down| D[(SQLite WAL)]
    B -->|Cache Hit| C[(Redis)]
    D -->|Populate 24h TTL| C


```

### Engineering Decisions
* **Collision-free, non-sequential codes:** Uses SQLite auto-incrementing IDs (via `sqlite_sequence`) encoded with `go-hashids` (minimum length 6). This avoids random-string collision retries while hiding database row counts.
* **Graceful degradation:** Redis acts as an optional cache layer. If the Redis server is unreachable at startup or drops mid-run, the service automatically falls back to SQLite (WAL mode with a 5-second busy timeout) with zero downtime.
* **`302 Found` redirects:** Keeps every redirect routed through the server rather than permanently cached by browsers, allowing future link expiration and click analytics.
* **Graceful shutdown:** Traps `SIGINT` and `SIGTERM` and drains in-flight HTTP requests using a 5-second context timeout.

---

## Benchmarks

Tested with **k6** against `GET /r/{id}` (`redirects: 0`) using **50 virtual users for 30 seconds** (`k6 run --summary-trend-stats="avg,min,med,max,p(95),p(99)" loadtest.js`):

| Mode (50 VUs, 30s) | Throughput | Median (`p50`) | Avg | `p95` | `p99` | Errors |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Remote Redis (LAN)** | 1,674 req/s | 28.67 ms | 29.65 ms | 38.30 ms | **47.64 ms** | 0% |
| **SQLite Only (Local)** | **5,641 req/s** | **0.57 ms** | **8.70 ms** | 42.25 ms | 68.92 ms | 0% |

### Without redis server (SQLite)
![UI Screenshot](assets/ss1.png)

### Using remote redis server
![UI Screenshot](assets/ss2.png)

### Takeaways
* **Throughput:** Local SQLite outperformed remote LAN Redis by **3.3×** because hot reads hit the OS page cache with zero network overhead, whereas the remote Redis instance added a ~20 ms LAN round-trip per request.
* **Tail Latency (`p99`):** Remote Redis delivered tighter, more predictable tail latency (`47.64 ms` vs `68.92 ms`). Under 50 concurrent VUs, SQLite's sub-millisecond median spiked at `p99` due to lock/CGo contention.

---

## Quick Start

### Prerequisites
* Go 1.22+
* CGO enabled (for `github.com/mattn/go-sqlite3`)
* *(Optional)* A running Redis instance

### Run Locally
```bash
git clone <repo-url>
cd <project-name>

# Set your Hashids salt
export HASH_CODE="your-secret-salt"
# If using redis
export RED_URL="ip address and port where your redis is running"
export RED_PASS="your password for redis"

# Start the server (listens on localhost:5053)
go run cmd/urlshortener/main.go
```

Open `http://localhost:5053` in your browser to use the web UI.

---

## API Reference

### Shorten a URL
```bash
curl -X POST http://localhost:5053/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "[https://example.com/very-long-url](https://example.com/very-long-url)"}'
```
* **`201 Created`:** Returns the shortened URL as a JSON string.
* **`400 Bad Request`:** Empty URL, invalid JSON, or non-HTTPS URL.

### Redirect
```bash
curl -i http://localhost:5053/r/<code_here>
```
* **`302 Found`:** Redirects to the original URL via the `Location` header.
* **`404 Not Found`:** Short code does not exist.

---

## Roadmap
* Per-IP token bucket rate limiting on `POST /shorten` (`429 Too Many Requests`).
* In-process L1 LRU cache in Go to combine sub-millisecond median latency with sub-5 ms `p99`.
* Link expiration (TTL) and asynchronous click analytics.