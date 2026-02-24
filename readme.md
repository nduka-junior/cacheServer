# Caching Proxy Server

A simple, production-like **caching reverse proxy** built in Go using Gin and Cobra.

This project is created as a learning example following the **roadmap.sh** Backend Developer path recommendations — specifically the task of building a caching HTTP proxy server.

## Features

- Forward requests to any origin server (configurable via `--origin`)
- In-memory caching for **GET** requests (with 5-minute TTL by default)
- Cache hit/miss logging with timestamps
- Custom X-Cache-Status header to easily verify caching behavior
- Cobra CLI interface with `--port` and `--origin` flags
- Gin-powered HTTP server
- Safe handling of redirects (301/302) and successful responses (200–399)

## Demo (how to test caching)

```bash
# Start the proxy
go run main.go caching-proxy --port 3000 --origin https://dummyjson.com

# First request → MISS + forwards to origin
curl http://localhost:3000/products/1

# Second request → HIT (served from cache, very fast)
curl http://localhost:3000/products/1

# Check headers to confirm
curl -v http://localhost:3000/products/1