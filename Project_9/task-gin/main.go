package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	srv := &http.Server{Addr: "127.0.0.1:8080", Handler: newRouter(newStore()), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	log.Println("http://127.0.0.1:8080")
	log.Fatal(srv.ListenAndServe())
}
