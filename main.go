package main

import (
	"html/template"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Router struct {
	mux *http.ServeMux
	// queries   *store.Queries
	pool      *pgxpool.Pool
	templates *template.Template

	GlobalMws []Middleware
}

func NewRouter(pool *pgxpool.Pool) (*Router, error) {
	// queries := store.New(pool)
	ro := Router{
		mux: http.NewServeMux(),
		// queries: queries,
		pool: pool,
	}

	err := ro.routes()
	if err != nil {
		return nil, err
	}

	return &ro, nil
}

func (ro *Router) routes() error {
	csrf := http.NewCrossOriginProtection()
	ro.GlobalMws = append(ro.GlobalMws,
		ro.Logging,   // the csrf handler should ideally go after logging,
		csrf.Handler, //     so caught 403s are logged.
	)

	ro.Handle("/", http.NotFound) // "/" is a catchall for routes not registered above
	ro.Handle("GET  /404", http.NotFound)

	return nil
}

func (ro *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ro.mux.ServeHTTP(w, r)
}

func (ro *Router) Handle(pattern string, f http.HandlerFunc, mws ...Middleware) {
	ro.mux.Handle(pattern, Chain(f, append(ro.GlobalMws, mws...)...))
}
