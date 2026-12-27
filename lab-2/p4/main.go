package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "redis:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		n, err := rdb.Incr(context.Background(), "visitors").Result()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Visitors: %d\n", n)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
