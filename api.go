package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gorilla/mux"
)

type APIHandler struct {
	taskManager *TaskManager
	config      *Config
}

func NewAPIHandler(taskManager *TaskManager, config *Config) *APIHandler {
	return &APIHandler{
		taskManager: taskManager,
		config:      config,
	}
}

func (h *APIHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	log.Println("Creating new task")

	task, err := h.taskManager.CreateTask()
	if err != nil {
		h.respondWithError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	response := CreateTaskResponse{
		TaskID: task.ID,
	}

	h.respondWithJSON(w, http.StatusCreated, response)
	log.Printf("Task created: %s", task.ID)
}

func (h *APIHandler) AddFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	taskID := vars["taskId"]

	var req AddFileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.URL == "" {
		h.respondWithError(w, http.StatusBadRequest, "URL is required")
		return
	}

	log.Printf("Adding file %s to task %s", req.URL, taskID)

	err := h.taskManager.AddFileToTask(taskID, req.URL)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := AddFileResponse{
		Message: "File added successfully",
	}

	h.respondWithJSON(w, http.StatusOK, response)
	log.Printf("File added to task %s: %s", taskID, req.URL)
}

func (h *APIHandler) GetTaskStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	taskID := vars["taskId"]

	task, err := h.taskManager.GetTask(taskID)
	if err != nil {
		h.respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	response := TaskStatusResponse{
		ID:          task.ID,
		Status:      task.Status,
		FilesCount:  len(task.Files),
		ArchiveURL:  task.ArchiveURL,
		Errors:      task.Errors,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.CompletedAt,
	}

	h.respondWithJSON(w, http.StatusOK, response)
}

func (h *APIHandler) DownloadArchive(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filepath.Base(filename) != filename {
		h.respondWithError(w, http.StatusBadRequest, "Invalid filename")
		return
	}

	archivePath := filepath.Join(h.config.ArchiveDir, filename)

	if _, err := os.Stat(archivePath); os.IsNotExist(err) {
		h.respondWithError(w, http.StatusNotFound, "Archive not found")
		return
	}

	log.Printf("Serving archive: %s", filename)

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")

	http.ServeFile(w, r, archivePath)
}

func (h *APIHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (h *APIHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	log.Printf("API Error: %s", message)
	response := ErrorResponse{Error: message}
	h.respondWithJSON(w, code, response)
}
