package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/simoouahbiGHALINOA/eco-telecom-analytics-engine/internal/analyticsengine"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	handler := analyticsengine.NewHandler(analyticsengine.SampleDataset(), time.Now)
	log.Printf("telecom analytics engine listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
