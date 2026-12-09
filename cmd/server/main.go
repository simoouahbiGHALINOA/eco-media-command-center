package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/simoouahbiGHALINOA/eco-media-command-center/internal/commandcenter"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	handler := commandcenter.NewHandler(commandcenter.SampleDataset(), time.Now)
	log.Printf("media command center listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
