package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

type TaskManager struct {
	storage    Storage
	downloader FileDownloader
	archiver   Archiver
	config     *Config
	taskQueue  chan *Task
	stopChan   chan struct{}
}

func NewTaskManager(storage Storage, downloader FileDownloader, archiver Archiver, config *Config) *TaskManager {
	return &TaskManager{
		storage:    storage,
		downloader: downloader,
		archiver:   archiver,
		config:     config,
		taskQueue:  make(chan *Task, 100),
		stopChan:   make(chan struct{}),
	}
}

func (tm *TaskManager) Start() {
	for i := 0; i < tm.config.MaxConcurrentTasks; i++ {
		go tm.worker(i)
	}
	log.Printf("Task manager started with %d workers", tm.config.MaxConcurrentTasks)
}

func (tm *TaskManager) Stop() {
	close(tm.stopChan)
	log.Println("Task manager stopped")
}

func (tm *TaskManager) CreateTask() (*Task, error) {
	if tm.storage.GetTasksCount() >= tm.config.MaxConcurrentTasks {
		return nil, fmt.Errorf("server is busy, maximum concurrent tasks reached")
	}

	task := tm.storage.CreateTask()
	return task, nil
}

func (tm *TaskManager) AddFileToTask(taskID, fileURL string) error {
	task, exists := tm.storage.GetTask(taskID)
	if !exists {
		return fmt.Errorf("task not found")
	}

	if task.Status != StatusPending {
		return fmt.Errorf("cannot add files to task in status: %s", task.Status)
	}

	if len(task.Files) >= tm.config.MaxFilesPerTask {
		return fmt.Errorf("maximum files per task reached")
	}

	task.AddFile(fileURL)
	tm.storage.UpdateTask(task)

	if task.IsReadyForProcessing() {
		select {
		case tm.taskQueue <- task:
			log.Printf("Task %s queued for processing", task.ID)
		default:
			log.Printf("Warning: task queue is full, task %s not queued", task.ID)
		}
	}

	return nil
}

func (tm *TaskManager) GetTask(taskID string) (*Task, error) {
	task, exists := tm.storage.GetTask(taskID)
	if !exists {
		return nil, fmt.Errorf("task not found")
	}
	return task, nil
}

func (tm *TaskManager) worker(workerID int) {
	log.Printf("Worker %d started", workerID)

	for {
		select {
		case <-tm.stopChan:
			log.Printf("Worker %d stopped", workerID)
			return
		case task := <-tm.taskQueue:
			log.Printf("Worker %d processing task %s", workerID, task.ID)
			tm.processTask(task)
		}
	}
}

func (tm *TaskManager) processTask(task *Task) {
	task.Status = StatusProcessing
	tm.storage.UpdateTask(task)

	tempDir := filepath.Join("temp", task.ID)
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			log.Printf("Warning: failed to clean temp directory %s: %v", tempDir, err)
		}
	}()

	var downloadedFiles []string
	var hasErrors bool

	for i := range task.Files {
		fileItem := &task.Files[i]
		log.Printf("Downloading file %s for task %s", fileItem.URL, task.ID)

		filePath, err := tm.downloader.DownloadFile(
			fileItem.URL,
			tempDir,
			tm.config.AllowedExtensions,
		)

		if err != nil {
			log.Printf("Failed to download %s: %v", fileItem.URL, err)
			fileItem.Status = "failed"
			fileItem.Error = err.Error()
			task.Errors = append(task.Errors, fmt.Sprintf("Failed to download %s: %s", fileItem.URL, err.Error()))
			hasErrors = true
		} else {
			fileItem.Status = "downloaded"
			fileItem.Filename = filepath.Base(filePath)
			downloadedFiles = append(downloadedFiles, filePath)
		}

		tm.storage.UpdateTask(task)
	}

	if len(downloadedFiles) > 0 {
		archivePath, err := tm.archiver.CreateArchive(downloadedFiles, task.ID, tm.config.ArchiveDir)
		if err != nil {
			log.Printf("Failed to create archive for task %s: %v", task.ID, err)
			task.Status = StatusFailed
			task.Errors = append(task.Errors, fmt.Sprintf("Failed to create archive: %s", err.Error()))
		} else {
			task.ArchivePath = archivePath
			task.ArchiveURL = fmt.Sprintf("/archives/%s", filepath.Base(archivePath))

			if hasErrors {
				task.Status = StatusCompleted
			} else {
				task.Status = StatusCompleted
			}

			log.Printf("Archive created for task %s: %s", task.ID, archivePath)
		}
	} else {
		task.Status = StatusFailed
		task.Errors = append(task.Errors, "No files were successfully downloaded")
		log.Printf("Task %s failed: no files downloaded", task.ID)
	}

	now := time.Now()
	task.CompletedAt = &now
	tm.storage.UpdateTask(task)

	log.Printf("Task %s processing completed with status: %s", task.ID, task.Status)
}
