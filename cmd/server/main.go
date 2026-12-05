package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"archsim/internal/api"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		// 8080 is the conventional default, but it's intercepted by
		// endpoint-security software on some machines (see README), so the
		// default here matches the frontend's own default API base URL.
		port = "8099"
	}
	// Browsers send Origin without a trailing slash, so strip one if it was
	// pasted in with the URL; otherwise CORS would never match.
	allowedOrigin := strings.TrimRight(os.Getenv("ALLOWED_ORIGIN"), "/")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	handler := api.NewRouter(allowedOrigin)

	addr := ":" + port
	log.Printf("architecture-bottleneck-simulator listening on %s (allowing origin %s)", addr, allowedOrigin)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
