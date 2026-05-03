package main

import (
	"log"
	"net/http"

	"github.com/leo-hope/ddd-go-examples/bootstrap"
)

func main() {
	app := bootstrap.NewApp()
	mux := bootstrap.NewHTTPServer(app)
	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
