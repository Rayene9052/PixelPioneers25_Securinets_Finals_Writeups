package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed web/*
var webFiles embed.FS

func routes(a *app) (http.Handler, error) {
	webRoot, err := fs.Sub(webFiles, "web")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", a.register)
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /listings", a.listingsHandler)
	mux.HandleFunc("GET /me", a.withAuth(a.me))
	mux.HandleFunc("POST /collection/add", a.withAuth(a.addCollection))
	mux.HandleFunc("GET /collection", a.withAuth(a.getCollection))
	mux.HandleFunc("GET /collection/export", a.withAuth(a.exportCollection))
	mux.Handle("GET /", http.FileServer(http.FS(webRoot)))
	return mux, nil
}

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	a := &app{db: db, tokens: newTokenStore(), assetRoot: "assets"}
	handler, err := routes(a)
	if err != nil {
		log.Fatal(err)
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("CardVault listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
