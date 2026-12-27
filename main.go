package main

import (
	"context"
	"embed"
	"flag"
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
	t, err := parseTemplates()
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	ro := Router{
		mux:       http.NewServeMux(),
		queries:   queries,
		pool:      pool,
		templates: t,
		sessions:  NewSessions(),
	}

	err = ro.routes()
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

	ro.Handle("GET  /g", ro.handleGiftView)
	ro.Handle("GET  /g/{id}", ro.handleGiftView)
	ro.Handle("POST /g/{id}/reveal", ro.handleGiftReveal)

	ro.Handle("GET  /new", ro.handleNewView, ro.RequireAuth)
	ro.Handle("POST /new", ro.handleNewPost, ro.RequireAuth)

	ro.Handle("GET  /manage", ro.handleManageView, ro.RequireAuth)
	ro.Handle("GET  /manage/{id}/edit", ro.handleManageEditView, ro.RequireAuth)
	ro.Handle("POST /manage/{id}/edit", ro.handleManageEdit, ro.RequireAuth)
	ro.Handle("POST /manage/{id}/delete", ro.handleManageDelete, ro.RequireAuth)

	ro.Handle("GET  /login", ro.handleLoginView)
	ro.Handle("POST /login", ro.handleLogin)
	ro.Handle("POST /logout", ro.handleLogout, ro.RequireAuth)

	ro.Handle("GET /{$}", ro.handleHome)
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
	godotenv.Load()
	ctx := context.Background()

	if handled, err := cli(); handled {
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	fmt.Println("hello, world!")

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

func cli() (bool, error) {
	password := flag.String("hash-password", "", "hash a password and print the argon2id hash")
	flag.Parse()

	if flag.NArg() > 0 {
		flag.Usage()
		return true, fmt.Errorf("invalid arguments")
	}

	if *password == "" {
		return false, nil
	}

	hash, err := hashPassword(*password)
	if err != nil {
		return true, err
	}

	fmt.Println(hash)
	return true, nil
}
