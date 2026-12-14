package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/alok-mishra143/ratelimit/internal/config"
	"github.com/alok-mishra143/ratelimit/internal/limiter"
	"github.com/alok-mishra143/ratelimit/internal/middleware"
	"github.com/alok-mishra143/ratelimit/internal/redis"
)

func ok(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "GET /health")
	fmt.Fprintln(w, "GET /api/f  (fixed window)")
	fmt.Fprintln(w, "GET /api/s  (sliding window)")
	fmt.Fprintln(w, "GET /api/t  (token bucket)")
}

func main() {
	ctx := context.Background()

	rdb, err := redis.NewClient(ctx)

	if err != nil {
		log.Fatal(err)
	}
	defer rdb.Close()

	// WARNING here will be all the alogo using middleware so that each route can get diffent alogo of ratelimit

	fixed := limiter.NewFixedWindow(rdb, 5, time.Minute)
	slideWindow := limiter.NewSlidingWindow(rdb, 5, time.Minute)
	tokenBucket := limiter.NewTokenBucket(rdb, 5, time.Minute)

	// INFO setting up  the http

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", ok)
	mux.HandleFunc("GET /", index)
	mux.Handle("GET /api/f", middleware.RateLimit(fixed, "fixed:/api/f", http.HandlerFunc(index)))
	mux.Handle("GET /api/s", middleware.RateLimit(slideWindow, "slide:/api/s", http.HandlerFunc(index)))
	mux.Handle("GET /api/t", middleware.RateLimit(tokenBucket, "token:/api/t", http.HandlerFunc(index)))

	port := config.Load().Port
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
