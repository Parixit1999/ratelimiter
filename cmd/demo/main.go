package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/Parixit1999/ratelimit"
)

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func main() {
	mgr := ratelimit.NewManager(5, 10, 60*time.Second)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		key := clientIP(r)
		if !mgr.Allow(key) {
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprintln(w, "rate limit exceeded")
			return
		}
		fmt.Fprintln(w, "ok")
	})
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
