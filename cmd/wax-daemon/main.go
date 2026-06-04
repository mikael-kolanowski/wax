package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/mikael-kolanowski/wax/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()

	srv := server.New()
	log.Printf("starting server on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv))
}
