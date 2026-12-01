package main

import (
	"log"
	"net"
	"net/http"
	"os"

	"example.com/ratelimit/ratelimit"
	"github.com/redis/go-redis/v9"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})

	// 10 requests burst, then 2 per second, per API key. 3 app instances.
	lim := ratelimit.New(rdb, 10, 2, 3)

	keyFn := func(r *http.Request) string {
		if k := r.Header.Get("X-API-Key"); k != "" {
			return "key:" + k
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		return "ip:" + host
	}
	hello := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})

	http.Handle("/", lim.Middleware(keyFn, hello))
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
