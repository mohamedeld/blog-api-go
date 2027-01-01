package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)



func main() {
	
	if err := run(); err != nil{
		log.Print(err)
		os.Exit(1)
	}

}

func run() error{
	url := os.Getenv("DATABASE_URL")

	if(url == ""){
		return fmt.Errorf("DATABASE_URL is not set")
	}

	db, err := openDB(url)
	if(err != nil){
		return err
	}

	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health",func(w http.ResponseWriter, r *http.Request){
		fmt.Fprintln(w,"API is running")
	})

	mux.HandleFunc("POST /api/preview", previewHandler)

	server := &http.Server{
		Addr: "localhost:8080",
		Handler:mux,
		ReadHeaderTimeout: 5 * time.Second,
	}


	fmt.Println("Server running on :8080")

 	return server.ListenAndServe()
}