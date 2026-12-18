package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Wishlist struct {
	ID    int      `json:"id"`
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

var db *pgxpool.Pool

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getWishlists(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(r.Context(),
		"SELECT id, name, items FROM wishlists ORDER BY created_at")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	lists := []Wishlist{}
	for rows.Next() {
		var l Wishlist
		if err := rows.Scan(&l.ID, &l.Name, &l.Items); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		lists = append(lists, l)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lists)
}

func saveWishlist(w http.ResponseWriter, r *http.Request) {
	var in Wishlist
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Items) != 3 {
		http.Error(w, "naam aur exactly 3 items chahiye", 400)
		return
	}
	for i := range in.Items {
		in.Items[i] = strings.TrimSpace(in.Items[i])
		if in.Items[i] == "" {
			http.Error(w, "teeno items bharo", 400)
			return
		}
	}

	_, err := db.Exec(r.Context(),
		`INSERT INTO wishlists (name, items) VALUES ($1, $2)
		 ON CONFLICT (name) DO UPDATE SET items = EXCLUDED.items`,
		in.Name, in.Items)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/wishlists", getWishlists)
	mux.HandleFunc("PUT /api/wishlists", saveWishlist)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("server on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, cors(mux)))
}
