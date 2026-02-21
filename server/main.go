package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

type CurrencyData struct {
	Bid string `json:"bid"`
}

type Price struct {
	ID     string       `json:"id" primaryKey:"true"`
	USDBRL CurrencyData `json:"USDBRL"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./database.db")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	http.HandleFunc("/cotacao", handler)
	http.ListenAndServe(":8080", nil)
}

func handler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		log.Println("Create request failed")
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("Request failed")
		return
	}
	defer resp.Body.Close()

	v, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Read response failed")
		return
	}

	var response Price
	err = json.Unmarshal(v, &response)
	if err != nil {
		log.Println("Request failed")
		return
	}

	response.ID = uuid.New().String()

	dbctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	saveToDatabase(dbctx, db, response)
	w.Write([]byte(response.USDBRL.Bid))
}

func saveToDatabase(dbctx context.Context, db *sql.DB, response Price) {
	insertSQL := `INSERT INTO cotacoes (id, bid) VALUES (?, ?)`
	_, err := db.ExecContext(dbctx, insertSQL, response.ID, response.USDBRL.Bid)
	if err != nil {
		log.Println("Failed to insert into database:", err)
	}
}
