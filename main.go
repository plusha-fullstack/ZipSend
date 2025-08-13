package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"
)

func main() {
	config := LoadConfig()

	storage := NewInMemoryStorage()
	downloader := NewFileDownloader()
	archiver := NewZipArchiver()
	taskManager := NewTaskManager(storage, downloader, archiver, config)
	apiHandler := NewAPIHandler(taskManager, config)

	taskManager.Start()

	router := mux.NewRouter()
	router.HandleFunc("/tasks", apiHandler.CreateTask).Methods("POST")
	router.HandleFunc("/tasks/{taskId}/files", apiHandler.AddFile).Methods("POST")
	router.HandleFunc("/tasks/{taskId}/status", apiHandler.GetTaskStatus).Methods("GET")
	router.HandleFunc("/archives/{filename}", apiHandler.DownloadArchive).Methods("GET")

	log.Printf("Server starting on port %d", config.Port)
	server := &http.Server{
		Addr:    config.GetAddress(),
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")
	taskManager.Stop()
}
