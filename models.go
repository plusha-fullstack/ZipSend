package main

import (
	"time"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusProcessing TaskStatus = "processing"
	StatusCompleted  TaskStatus = "completed"
	StatusFailed     TaskStatus = "failed"
)

type FileItem struct {
	URL      string `json:"url"`
	Status   string `json:"status"` // "pending", "downloaded", "failed"
	Error    string `json:"error,omitempty"`
	Filename string `json:"filename,omitempty"`
}

type Task struct {
	ID          string     `json:"id"`
	Status      TaskStatus `json:"status"`
	Files       []FileItem `json:"files"`
	ArchivePath string     `json:"archive_path,omitempty"`
	ArchiveURL  string     `json:"archive_url,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Errors      []string   `json:"errors,omitempty"`
}

func (t *Task) IsReadyForProcessing() bool {
	return len(t.Files) == 3 && t.Status == StatusPending
}

func (t *Task) AddFile(url string) {
	t.Files = append(t.Files, FileItem{
		URL:    url,
		Status: "pending",
	})
}

func (t *Task) GetFailedFiles() []string {
	var failed []string
	for _, file := range t.Files {
		if file.Status == "failed" {
			failed = append(failed, file.URL)
		}
	}
	return failed
}

type CreateTaskRequest struct{}

type CreateTaskResponse struct {
	TaskID string `json:"task_id"`
}

type AddFileRequest struct {
	URL string `json:"url"`
}

type AddFileResponse struct {
	Message string `json:"message"`
}

type TaskStatusResponse struct {
	ID          string     `json:"id"`
	Status      TaskStatus `json:"status"`
	FilesCount  int        `json:"files_count"`
	ArchiveURL  string     `json:"archive_url,omitempty"`
	Errors      []string   `json:"errors,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
