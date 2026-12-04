package main

import "net/http"

// healthHandler is a cheap process-level liveness probe. It deliberately does
// not call external dependencies so an unhealthy Redis or Kafka connection can
// be diagnosed independently instead of causing cascading probe failures.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	respond(w, http.StatusOK, map[string]string{"status": "ok"}, "")
}
