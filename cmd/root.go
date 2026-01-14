package cmd

import (
	"flag"

	"github.com/FabriOrtiz40/gocrudgen/internal/config"
	"github.com/FabriOrtiz40/gocrudgen/internal/prompt"
)

func ParseConfig() config.Config {
	var cfg config.Config

	flag.StringVar(&cfg.Module, "module", "", "go module name")
	flag.StringVar(&cfg.Dir, "dir", "", "project directory")
	flag.StringVar(&cfg.Entity, "entity", "", "entity name (CamelCase)")
	flag.StringVar(&cfg.Table, "table", "", "table name")
	flag.StringVar(&cfg.DB, "db", "", "database type")

	flag.Parse()

	if cfg.Module == "" {
		cfg.Module = prompt.Ask("Go module")
	}
	if cfg.Dir == "" {
		cfg.Dir = prompt.Ask("Project directory")
	}
	if cfg.Entity == "" {
		cfg.Entity = prompt.Ask("Entity name")
	}
	if cfg.Table == "" {
		cfg.Table = prompt.Ask("Table name")
	}
	if cfg.DB == "" {
		cfg.DB = prompt.Ask("Database (sqlite/postgres/mysql)")
	}

	return cfg
}
