package main

import (
	"log"

	"github.com/FabriOrtiz40/gocrudgen/cmd"
	"github.com/FabriOrtiz40/gocrudgen/internal/scaffold"
)

func main() {
	cfg := cmd.ParseConfig()

	if err := scaffold.InitProject(cfg); err != nil {
		log.Fatal(err)
	}
}
