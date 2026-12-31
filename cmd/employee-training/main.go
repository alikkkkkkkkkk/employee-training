package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"employee-training/internal/store"
	"employee-training/internal/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	dbPath := flag.String("db", "training.db", "SQLite database path")
	seed := flag.Bool("seed", false, "prepare demo accounts and exit")
	showcase := flag.Bool("seed-showcase", false, "prepare accounts and unlock the final exam for a fresh second employee")
	platform := flag.Bool("seed-platform", false, "prepare platform demo and exit")
	saas := flag.Bool("seed-saas", false, "create two synthetic organizations on a new database")
	migrate := flag.Bool("migrate", false, "apply pending SQLite migrations and exit")
	static := flag.String("static", "frontend/dist", "built React application")
	flag.Parse()
	actions := 0
	for _, selected := range []bool{*seed, *showcase, *platform, *saas, *migrate} {
		if selected {
			actions++
		}
	}
	if actions > 1 {
		log.Fatal("Select one database operation at a time")
	}
	if *migrate {
		if err := store.Migrate(*dbPath); err != nil {
			log.Fatal(err)
		}
		log.Print("Database ready")
		return
	}
	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *seed || *showcase || *platform || *saas {
		prepare := db.Seed
		if *saas {
			prepare = db.SeedSaaS
		}
		if *platform {
			prepare = db.SeedPlatform
		}
		if *showcase {
			prepare = db.SeedShowcase
		}
		if err := prepare(); err != nil {
			log.Fatal(err)
		}
		log.Print("Demo accounts ready")
		return
	}
	mux := http.NewServeMux()
	mux.Handle("/", web.New(db))
	mux.Handle("GET /app/assets/", http.StripPrefix("/app/", http.FileServer(http.Dir(*static))))
	mux.HandleFunc("GET /app/", func(w http.ResponseWriter, r *http.Request) {
		index := *static + "/index.html"
		if _, err := os.Stat(index); err != nil {
			http.Error(w, "Сначала соберите интерфейс командой make build", 503)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, index)
	})
	server := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 90 * time.Second}
	log.Printf("Listening on http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}
