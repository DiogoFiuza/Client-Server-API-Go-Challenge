package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	// Create a context with a timeout and a cancel
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	// Create a new request with the context
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Println("Error: Request timed out when create a request")
			return
		}
		panic(err)
	}

	//Create file to save the response
	file, err := os.Create("cotacao.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Do a request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Println("Error: Request timed out when doing request")
			return
		}
		panic(err)
	}
	defer resp.Body.Close()

	// Parse the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	// Write the response to the file
	_, err = file.Write([]byte("Dólar: " + string(body)))
	if err != nil {
		panic(err)
	}
}
