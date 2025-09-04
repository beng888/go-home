package main

import (
	"fmt"
	"net/http"

	"github.com/beng888/go-home/internal/handlers"
	"github.com/beng888/go-home/internal/utils"
)

func main() {
	utils.InitDotEnv()

	srv := http.Server{
		Addr:    ":8080",
		Handler: handlers.Handler(),
	}

	fmt.Println("Server is running on http://localhost:8080")
	srv.ListenAndServe()
}
