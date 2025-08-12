package main

import (
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/HLerman/tasks/internal/config"
	"github.com/HLerman/tasks/internal/ui"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	tasksDir := filepath.Join(home, ".tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		log.Fatal(err)
	}

	cfg, err := config.LoadConfig(filepath.Join(tasksDir, "config.yaml"))
	if err != nil {
		log.Fatal(err)
	}

	p := tea.NewProgram(ui.NewModel(tasksDir, cfg))
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}

	if err := config.SaveConfig(filepath.Join(tasksDir, "config.yaml"), cfg); err != nil {
		log.Fatal(err)
	}
}
