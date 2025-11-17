package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/GuyOz5252/todo-cli/cmd"
	fileRepository "github.com/GuyOz5252/todo-cli/internal/storage"
)

func main() {
	repoPath, err := defaultRepoPath()
	if err != nil {
		log.Fatalf("determine repository path: %v", err)
	}

	repository, err := fileRepository.CreateRepository(repoPath)
	if err != nil {
		log.Fatalf("initialise repository: %v", err)
	}

	cmd.Execute(repository)
}

func defaultRepoPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(configDir, "todo-cli")
	return filepath.Join(dir, "todos.json"), nil
}
