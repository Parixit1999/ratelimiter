# Go Rate Limiter — Lightweight, Fast, and Thread-Safe

This project is a simple yet powerful **in-memory rate limiter** built in Go using the [**token bucket algorithm**](https://www.geeksforgeeks.org/computer-networks/token-bucket-algorithm/).  
It’s perfect for limiting requests per user, IP, or API key in backend services.  
Everything is written from scratch — no dependencies, fully tested, and ready to plug into real systems.

---

## What It Does

- Smooth, token-bucket based rate limiting  
- Thread-safe — works across concurrent goroutines  
- Supports **per-key** limits (per-user, per-IP, per-endpoint)  
- Fully unit-tested with a **fake clock** (fast, no sleeps)  
- Includes a **demo HTTP server** you can run right away  
- Easy to extend — Redis integration coming next  

---

##  Installation

```bash
go get github.com/yourname/ratelimit
```

## Test with curl

for i in {1..12}; do curl -s http://localhost:8080/; done

## Output 

ok ok ok ok ok ok ok ok ok ok rate limit exceededrate limit exceeded

