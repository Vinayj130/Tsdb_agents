// limiter/main.go
package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"sync"
	"time"
)

type TokenBucket struct {
	rate  float64
	burst float64
	tokens float64
	last  time.Time
	mu    sync.Mutex
}

func New(rate float64) *TokenBucket {
	return &TokenBucket{rate: rate, burst: rate * 2, tokens: rate, last: time.Now()}
}

func (b *TokenBucket) Allow(n float64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(b.burst, b.tokens+elapsed*b.rate)
	b.last = now
	if b.tokens >= n {
		b.tokens -= n
		return true
	}
	return false
}

func main() {
	tb := New(1000) // 1000 tokens/sec
	http.HandleFunc("/allow", func(w http.ResponseWriter, r *http.Request) {
		// simple query ?n=...
		n := 1.0
		if !tb.Allow(n) {
			w.WriteHeader(429)
			w.Write([]byte("denied"))
			return
		}
		w.Write([]byte("ok"))
	})
	log.Println("limiter listening :9200")
	log.Fatal(http.ListenAndServe(":9200", nil))
}

func main() {
	tb := New(1000)
	http.HandleFunc("/allow", func(w http.ResponseWriter, r *http.Request)  {
		n := 1.0
		if !tb.Allow(n) {
			w.WriteHeader(429)
			w.Write([]byte("denied"))
			return
		}
		w.Write([]byte("ok"))
	})
	log.Println("limiter listening :9200")
	log.Fatal(http.ListenAndServe("9200", nil))
}