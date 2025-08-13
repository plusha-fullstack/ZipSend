package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port               int
	MaxConcurrentTasks int
	MaxFilesPerTask    int
	AllowedExtensions  []string
	ArchiveDir         string
}

func LoadConfig() *Config {
	config := &Config{
		Port:               8080,
		MaxConcurrentTasks: 3,
		MaxFilesPerTask:    3,
		AllowedExtensions:  []string{".pdf", ".jpeg", ".jpg"},
		ArchiveDir:         "./archives",
	}

	if port := os.Getenv("PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			config.Port = p
		}
	}

	if extensions := os.Getenv("ALLOWED_EXTENSIONS"); extensions != "" {
		config.AllowedExtensions = strings.Split(extensions, ",")
	}

	if archiveDir := os.Getenv("ARCHIVE_DIR"); archiveDir != "" {
		config.ArchiveDir = archiveDir
	}

	if err := os.MkdirAll(config.ArchiveDir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create archive directory: %v", err))
	}

	return config
}

func (c *Config) GetAddress() string {
	return fmt.Sprintf(":%d", c.Port)
}
