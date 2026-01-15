package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/FabriOrtiz40/gocrudgen/internal/config"
	"github.com/FabriOrtiz40/gocrudgen/internal/templates"
)

func InitProject(cfg config.Config) error {
	fmt.Println("Generando proyecto con arquitectura por capas...")

	// Crear estructura de directorios
	if err := createDirectories(cfg); err != nil {
		return fmt.Errorf("error creando directorios: %w", err)
	}

	// Inicializar módulo Go
	if err := initGoModule(cfg); err != nil {
		return fmt.Errorf("error inicializando módulo: %w", err)
	}

	// Generar archivos principales
	if err := generateMainFiles(cfg); err != nil {
		return fmt.Errorf("error generando archivos principales: %w", err)
	}

	// Generar capa de dominio
	if err := generateDomainLayer(cfg); err != nil {
		return fmt.Errorf("error generando capa de dominio: %w", err)
	}

	// Generar capa de datos
	if err := generateDataLayer(cfg); err != nil {
		return fmt.Errorf("error generando capa de datos: %w", err)
	}

	// Generar capa de use cases (handlers)
	if err := generateUseCasesLayer(cfg); err != nil {
		return fmt.Errorf("error generando use cases: %w", err)
	}

	// Generar capa de servidor (routers y middlewares)
	if err := generateServerLayer(cfg); err != nil {
		return fmt.Errorf("error generando servidor: %w", err)
	}

	// Generar helpers
	if err := generateHelpers(cfg); err != nil {
		return fmt.Errorf("error generando helpers: %w", err)
	}

	// Generar archivos de configuración
	if err := generateConfigFiles(cfg); err != nil {
		return fmt.Errorf("error generando archivos de configuración: %w", err)
	}

	// Instalar dependencias
	if err := installDependencies(cfg); err != nil {
		return fmt.Errorf("error instalando dependencias: %w", err)
	}

	fmt.Println("✓ Proyecto generado exitosamente!")
	fmt.Printf("✓ Ubicación: %s\n", cfg.Dir)
	fmt.Println("\nPróximos pasos:")
	fmt.Println("1. cd", cfg.Dir)
	fmt.Println("2. Copia .env-example a .env y configura las variables")
	fmt.Println("3. go run cmd/main.go")

	return nil
}

func createDirectories(cfg config.Config) error {
	entityLower := strings.ToLower(cfg.Entity)

	dirs := []string{
		cfg.Dir,
		filepath.Join(cfg.Dir, "cmd"),
		filepath.Join(cfg.Dir, "cmd", "config"),
		filepath.Join(cfg.Dir, "internal"),
		filepath.Join(cfg.Dir, "internal", "data"),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure"),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository"),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", "get"),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", "post"),
		filepath.Join(cfg.Dir, "internal", "server"),
		filepath.Join(cfg.Dir, "internal", "server", "middlewares"),
		filepath.Join(cfg.Dir, "internal", "server", "routes"),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router"),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", "get"),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", "post"),
		filepath.Join(cfg.Dir, "pkg"),
		filepath.Join(cfg.Dir, "pkg", "domain"),
		filepath.Join(cfg.Dir, "pkg", "use_cases"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", "get"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", "post"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "helpers"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "helpers", "formatters"),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "helpers", "validators"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return nil
}

func initGoModule(cfg config.Config) error {
	cmd := exec.Command("go", "mod", "init", cfg.Module)
	cmd.Dir = cfg.Dir
	return cmd.Run()
}

func generateMainFiles(cfg config.Config) error {
	files := map[string]string{
		filepath.Join(cfg.Dir, "cmd", "main.go"):               templates.MainTemplate(cfg),
		filepath.Join(cfg.Dir, "cmd", "config", "config.go"):   templates.ConfigTemplate(),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

func generateDomainLayer(cfg config.Config) error {
	entityLower := strings.ToLower(cfg.Entity)
	path := filepath.Join(cfg.Dir, "pkg", "domain", entityLower+".go")
	return os.WriteFile(path, []byte(templates.DomainModelTemplate(cfg)), 0644)
}

func generateDataLayer(cfg config.Config) error {
	entityLower := strings.ToLower(cfg.Entity)

	files := map[string]string{
		filepath.Join(cfg.Dir, "internal", "data", "configDb.go"): templates.DBConfigTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "data", "db.go"):       templates.DBInterfaceTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", "get", "IGet"+cfg.Entity+"sRepository.go"): templates.GetRepositoryInterfaceTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", "get", "get"+cfg.Entity+"ProfileRepository.go"): templates.GetRepositoryTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", "post", "IPost"+cfg.Entity+"sRepository.go"): templates.PostRepositoryInterfaceTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", "post", "create"+cfg.Entity+"Repository.go"): templates.PostRepositoryTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "data", "infrastructure", entityLower+"Repository", entityLower+"Repository.go"): templates.RepositoryMainTemplate(cfg),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

func generateUseCasesLayer(cfg config.Config) error {
	entityLower := strings.ToLower(cfg.Entity)

	files := map[string]string{
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", "get", "IGet"+cfg.Entity+"sHandler.go"): templates.GetHandlerInterfaceTemplate(cfg),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", "get", "get"+cfg.Entity+"ProfileHandler.go"): templates.GetHandlerTemplate(cfg),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", "post", "IPost"+cfg.Entity+"sHandler.go"): templates.PostHandlerInterfaceTemplate(cfg),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", "post", "create"+cfg.Entity+"Handler.go"): templates.PostHandlerTemplate(cfg),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "handlers", entityLower+"Handler", entityLower+"Handler.go"): templates.HandlerMainTemplate(cfg),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

func generateServerLayer(cfg config.Config) error {
	entityLower := strings.ToLower(cfg.Entity)

	files := map[string]string{
		filepath.Join(cfg.Dir, "internal", "server", "api.go"):                                                      templates.ServerAPITemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "server", "middlewares", "cores.go"):                                     templates.CorsMiddlewareTemplate(),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", "get", "mainGet.go"):           templates.GetRouterTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", "get", "routes.go"):            templates.GetRouterRoutesTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", "post", "routes.go"):           templates.PostRouterTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", "post", "mainPost.go"):         templates.PostRouterRoutesTemplate(cfg),
		filepath.Join(cfg.Dir, "internal", "server", "routes", entityLower+"Router", entityLower+"Router.go"):       templates.RouterMainTemplate(cfg),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

func generateHelpers(cfg config.Config) error {
	files := map[string]string{
		filepath.Join(cfg.Dir, "pkg", "use_cases", "helpers", "formatters", "formatterUtil.go"):  templates.FormattersHelperTemplate(),
		filepath.Join(cfg.Dir, "pkg", "use_cases", "helpers", "validators", "validatorsUtils.go"): templates.ValidatorsHelperTemplate(),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

func generateConfigFiles(cfg config.Config) error {
	files := map[string]string{
		filepath.Join(cfg.Dir, ".env-example"): templates.EnvExampleTemplate(cfg),
		filepath.Join(cfg.Dir, ".gitignore"):   templates.GitignoreTemplate(),
		filepath.Join(cfg.Dir, "README.md"):    templates.ReadmeTemplate(cfg),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

func installDependencies(cfg config.Config) error {
	fmt.Println("\nInstalando dependencias...")

	dependencies := []string{
		"github.com/labstack/echo/v4",
		"github.com/joho/godotenv",
		"github.com/Lorahmir2024/lorahmir_library",
	}

	// Agregar driver de base de datos según configuración
	switch cfg.DB {
	case "mysql":
		dependencies = append(dependencies, "github.com/go-sql-driver/mysql")
	case "postgres":
		dependencies = append(dependencies, "github.com/lib/pq")
	case "sqlite":
		dependencies = append(dependencies, "github.com/mattn/go-sqlite3")
	}

	for _, dep := range dependencies {
		cmd := exec.Command("go", "get", dep)
		cmd.Dir = cfg.Dir
		if err := cmd.Run(); err != nil {
			fmt.Printf("⚠ Advertencia: No se pudo instalar %s: %v\n", dep, err)
		}
	}

	// go mod tidy
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = cfg.Dir
	return cmd.Run()
}
