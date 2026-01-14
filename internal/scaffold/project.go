package scaffold

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/FabriOrtiz40/gocrudgen/internal/config"
)

func InitProject(cfg config.Config) error {
	if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
		return err
	}

	cmd := exec.Command("go", "mod", "init", cfg.Module)
	cmd.Dir = cfg.Dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}

	mainPath := fmt.Sprintf("%s/main.go", cfg.Dir)
	mainContent := `package main

func main() {
	println("` + cfg.Entity + ` service running")
}
`
	return os.WriteFile(mainPath, []byte(mainContent), 0644)
}
