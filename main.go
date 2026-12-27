package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/nxrmqlly/gifts/store"
)

type Router struct {
	mux       *http.ServeMux
	queries   *store.Queries
	pool      *pgxpool.Pool
	templates *template.Template
	sessions  *Sessions

	GlobalMws []Middleware
}

func NewRouter(pool *pgxpool.Pool) (*Router, error) {
	queries := store.New(pool)
	ro := Router{
		mux:      http.NewServeMux(),
		queries:  queries,
		pool:     pool,
		sessions: NewSessions(),
	}

	err := ro.routes()
	if err != nil {
		return nil, err
	}

	return &ro, nil
}

//go:embed static
var staticFS embed.FS

func (ro *Router) routes() error {
	csrf := http.NewCrossOriginProtection()
	ro.GlobalMws = append(ro.GlobalMws,
		ro.Logging,   // the csrf handler should ideally go after logging,
		csrf.Handler, //     so caught 403s are logged.
	)

	staticFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		return err
	}

	ro.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))

	ro.Handle("GET  /g/{id}", ro.handleGiftView)
	ro.Handle("POST /g/{id}/reveal", ro.handleGiftReveal)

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

func main() {
	fmt.Println("hello, world!")

	godotenv.Load()
	ctx := context.Background()

	if err := store.Migrate(ctx, os.Getenv("POSTGRES_CONNSTR")); err != nil {
		log.Fatal(err)
	}
	log.Println("migrations: ok")

	poolCfg, err := pgxpool.ParseConfig(os.Getenv("POSTGRES_CONNSTR"))
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	router, err := NewRouter(pool)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("BIND_ADDR ==== %s", os.Getenv("BIND_ADDR"))

	srv := http.Server{
		Addr:    os.Getenv("BIND_ADDR"),
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
