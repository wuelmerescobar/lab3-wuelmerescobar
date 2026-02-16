package routes

import (
	"net/http"

	"github.com/wuelmerescobar/lab3-wuelmerescobar/internal/handlers"
	"github.com/wuelmerescobar/lab3-wuelmerescobar/internal/middleware"
)

// SetupRoutes configures application routes and is returning the configured mux
func SetupRoutes(mux *http.ServeMux) *http.ServeMux {
	if mux == nil {
		mux = http.NewServeMux()
	}

	mux.Handle("/", chain(http.HandlerFunc(handlers.HomeHandler)))
	mux.Handle("/about", chain(http.HandlerFunc(handlers.AboutHandler)))
	mux.Handle("/contact", chain(http.HandlerFunc(handlers.ContactHandler)))
	mux.Handle("/quote", chain(http.HandlerFunc(handlers.QuoteHandler)))

	// Lab 3 JSON routes
	mux.Handle("/data", chain(http.HandlerFunc(handlers.GetDataJSON)))       // GET
	mux.Handle("/data/post", chain(http.HandlerFunc(handlers.PostDataJSON))) // POST

	return mux
}

// chain applies middleware in order.
func chain(h http.Handler) http.Handler {
	h = middleware.TimingMiddleware(h)
	h = middleware.LoggingMiddleware(h)
	return h
}
