package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"

	"github.com/gorilla/mux"
)

var orderInstances = []string{
	"http://localhost:8081",
	"http://localhost:8082",
}
var counter uint64

func proxyHandler(targets []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idx := atomic.AddUint64(&counter, 1)
		target := targets[int(idx)%len(targets)]
		remote, _ := url.Parse(target)
		proxy := httputil.NewSingleHostReverseProxy(remote)
		proxy.ServeHTTP(w, r)
	}
}

func main() {
	r := mux.NewRouter()
	r.PathPrefix("/order").Handler(proxyHandler(orderInstances))

	log.Println("API Gateway running on port 7070")
	http.ListenAndServe(":7070", r)
}
