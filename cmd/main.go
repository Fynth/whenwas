package main

import (
	"fmt"
	"log"
	"net/http"
	"whenwas/handler"
	"whenwas/service"
)

func main() {
	archiveService := service.NewArchiveService()
	whenWasHandler := handler.NewWhenWasHandler(archiveService)
	http.HandleFunc("/whenwas", whenWasHandler.Handle)
	fmt.Println("Сервис запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
