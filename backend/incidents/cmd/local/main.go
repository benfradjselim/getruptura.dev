// Command local serves the survey endpoints on :8080 for tests, with the
// same environment as the function.
package main

import (
	"log"
	"net/http"

	"github.com/benfradjselim/getruptura.dev/backend/incidents"
)

func main() {
	log.Fatal(http.ListenAndServe(":8080", http.HandlerFunc(incidents.Handle)))
}
