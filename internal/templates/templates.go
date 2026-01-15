package templates

import (
	"fmt"
	"strings"

	"github.com/FabriOrtiz40/gocrudgen/internal/config"
)

// MainTemplate genera el archivo main.go
func MainTemplate(cfg config.Config) string {
	return `package main

import (
	"` + cfg.Module + `/cmd/config"
	"` + cfg.Module + `/internal/server"
)

func init() {
	config.Config()
}

func main() {
	s := server.Server{}
	s.Start()
}
`
}

// ConfigTemplate genera cmd/config/config.go
func ConfigTemplate() string {
	return `package config

import (
	"log"

	"github.com/joho/godotenv"
)

func Config() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}
}
`
}

// DomainModelTemplate genera el modelo de dominio
func DomainModelTemplate(cfg config.Config) string {
	entityLower := strings.ToLower(cfg.Entity)
	return fmt.Sprintf(`package domain

type %s struct {
	%sId       int64  `+"`json:\"%s_id,omitempty\"`"+`
	%sToken    string `+"`json:\"%s_token,omitempty\"`"+`
	Name        string `+"`json:\"name,omitempty\"`"+`
	Description string `+"`json:\"description,omitempty\"`"+`
	CreatedAt   string `+"`json:\"created_at,omitempty\"`"+`
	ModifiedAt  string `+"`json:\"modified_at,omitempty\"`"+`
	Active      bool   `+"`json:\"active,omitempty\"`"+`
}
`, cfg.Entity, cfg.Entity, entityLower, cfg.Entity, entityLower)
}

// DBConfigTemplate genera internal/data/configDb.go
func DBConfigTemplate(cfg config.Config) string {
	driver := "mysql"
	importDriver := `_ "github.com/go-sql-driver/mysql"`

	if cfg.DB == "postgres" {
		driver = "postgres"
		importDriver = `_ "github.com/lib/pq"`
	} else if cfg.DB == "sqlite" {
		driver = "sqlite3"
		importDriver = `_ "github.com/mattn/go-sqlite3"`
	}

	return `package data

import (
	"database/sql"
	"log"
	"os"

	` + importDriver + `
)

type ConfigDb interface {
	ConnectionDb() (*sql.DB, error)
	CheckDb() bool
	TransactionDb() (*sql.DB, *sql.Tx, error)
}

type ` + strings.Title(cfg.DB) + `DB struct{}

func (db ` + strings.Title(cfg.DB) + `DB) ConnectionDb() (*sql.DB, error) {
	connection, err := sql.Open("` + driver + `", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	return connection, nil
}

func (db ` + strings.Title(cfg.DB) + `DB) CheckDb() bool {
	connection, err := db.ConnectionDb()
	if err != nil {
		log.Fatal(err.Error())
		return false
	}
	defer connection.Close()

	err = connection.Ping()
	if err != nil {
		log.Fatal(err.Error())
		return false
	}

	return true
}

func (db ` + strings.Title(cfg.DB) + `DB) TransactionDb() (*sql.DB, *sql.Tx, error) {
	connection, err := db.ConnectionDb()
	if err != nil {
		return nil, nil, err
	}

	txn, err := connection.Begin()
	if err != nil {
		return nil, nil, err
	}

	return connection, txn, err
}
`
}

// DBInterfaceTemplate genera internal/data/db.go
func DBInterfaceTemplate(cfg config.Config) string {
	return `package data

type DB struct {
	` + strings.Title(cfg.DB) + `DB
}

func (db *DB) New() {
	db.` + strings.Title(cfg.DB) + `DB = ` + strings.Title(cfg.DB) + `DB{}
}
`
}

// GetRepositoryInterfaceTemplate genera interfaz del repositorio GET
func GetRepositoryInterfaceTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	return `package get

import (
	"database/sql"

	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type IGet` + entityPlural + `Repository interface {
	Get` + cfg.Entity + `Profile(` + strings.ToLower(cfg.Entity) + `Token string, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status)
}
`
}

// GetRepositoryTemplate genera implementación del repositorio GET
func GetRepositoryTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package get

import (
	"database/sql"

	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type Get` + entityPlural + `Repository struct{}

func (repo Get` + entityPlural + `Repository) Get` + cfg.Entity + `Profile(` + entityLower + `Token string, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status) {
	query := "SELECT * FROM ` + cfg.Table + ` WHERE ` + entityLower + `_token = ?"

	getStmt, err := txn.Prepare(query)
	if err != nil {
		return domain.` + cfg.Entity + `{}, pkgStatus.DBInitError
	}
	defer getStmt.Close()

	rows, err := getStmt.Query(` + entityLower + `Token)
	if err != nil {
		return domain.` + cfg.Entity + `{}, pkgStatus.DBQueryError
	}
	defer rows.Close()

	var obj domain.` + cfg.Entity + `
	for rows.Next() {
		err := rows.Scan(
			&obj.` + cfg.Entity + `Id,
			&obj.` + cfg.Entity + `Token,
			&obj.Name,
			&obj.Description,
			&obj.CreatedAt,
			&obj.ModifiedAt,
			&obj.Active,
		)
		if err != nil {
			return obj, pkgStatus.DBScanError
		}
	}

	return obj, pkgStatus.OK
}
`
}

// PostRepositoryInterfaceTemplate genera interfaz del repositorio POST
func PostRepositoryInterfaceTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	return `package post

import (
	"database/sql"

	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type IPost` + entityPlural + `Repository interface {
	Create` + cfg.Entity + `(obj domain.` + cfg.Entity + `, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status)
}
`
}

// PostRepositoryTemplate genera implementación del repositorio POST
func PostRepositoryTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package post

import (
	"database/sql"

	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type Post` + entityPlural + `Repository struct{}

func (repo Post` + entityPlural + `Repository) Create` + cfg.Entity + `(obj domain.` + cfg.Entity + `, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status) {
	query := "INSERT INTO ` + cfg.Table + ` (` + entityLower + `_token, name, description) VALUES (?, ?, ?)"

	stmt, err := txn.Prepare(query)
	if err != nil {
		return domain.` + cfg.Entity + `{}, pkgStatus.DBInitError
	}
	defer stmt.Close()

	result, err := stmt.Exec(obj.` + cfg.Entity + `Token, obj.Name, obj.Description)
	if err != nil {
		return domain.` + cfg.Entity + `{}, pkgStatus.DBQueryError
	}

	id, _ := result.LastInsertId()
	obj.` + cfg.Entity + `Id = id

	return obj, pkgStatus.OK
}
`
}

// RepositoryMainTemplate genera el agregador de repositorios
func RepositoryMainTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package ` + entityLower + `Repository

import (
	"` + cfg.Module + `/internal/data/infrastructure/` + entityLower + `Repository/get"
	"` + cfg.Module + `/internal/data/infrastructure/` + entityLower + `Repository/post"
)

type ` + entityPlural + `Repository struct {
	GET  get.Get` + entityPlural + `Repository
	POST post.Post` + entityPlural + `Repository
}

func (repo *` + entityPlural + `Repository) New() {
	repo.GET = get.Get` + entityPlural + `Repository{}
	repo.POST = post.Post` + entityPlural + `Repository{}
}
`
}

// GetHandlerInterfaceTemplate genera interfaz del handler GET
func GetHandlerInterfaceTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	return `package get

import (
	"database/sql"

	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type IGet` + entityPlural + `Handler interface {
	Get` + cfg.Entity + `Profile(` + strings.ToLower(cfg.Entity) + `Token string, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status)
}
`
}

// GetHandlerTemplate genera implementación del handler GET
func GetHandlerTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package get

import (
	"database/sql"

	"` + cfg.Module + `/internal/data/infrastructure/` + entityLower + `Repository"
	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type Get` + entityPlural + `Handler struct {
	Repository ` + entityLower + `Repository.` + entityPlural + `Repository
}

func (h Get` + entityPlural + `Handler) Get` + cfg.Entity + `Profile(` + entityLower + `Token string, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status) {
	defer txn.Rollback()
	h.Repository.New()

	if ` + entityLower + `Token == "" {
		return domain.` + cfg.Entity + `{}, pkgStatus.BadRequest
	}

	response, status := h.Repository.GET.Get` + cfg.Entity + `Profile(` + entityLower + `Token, txn)
	if status != pkgStatus.OK {
		return domain.` + cfg.Entity + `{}, status
	}

	txn.Commit()
	return response, status
}
`
}

// PostHandlerInterfaceTemplate genera interfaz del handler POST
func PostHandlerInterfaceTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	return `package post

import (
	"database/sql"

	"` + cfg.Module + `/pkg/domain"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type IPost` + entityPlural + `Handler interface {
	Create` + cfg.Entity + `(obj domain.` + cfg.Entity + `, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status)
}
`
}

// PostHandlerTemplate genera implementación del handler POST
func PostHandlerTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package post

import (
	"database/sql"

	"` + cfg.Module + `/internal/data/infrastructure/` + entityLower + `Repository"
	"` + cfg.Module + `/pkg/domain"
	"` + cfg.Module + `/pkg/use_cases/helpers/formatters"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
)

type Post` + entityPlural + `Handler struct {
	Repository ` + entityLower + `Repository.` + entityPlural + `Repository
}

func (h Post` + entityPlural + `Handler) Create` + cfg.Entity + `(obj domain.` + cfg.Entity + `, txn *sql.Tx) (domain.` + cfg.Entity + `, pkgStatus.Status) {
	defer txn.Rollback()
	h.Repository.New()

	obj.Name = formatters.FormatStringToLowerAndTrim(obj.Name)

	if obj.Name == "" {
		return domain.` + cfg.Entity + `{}, pkgStatus.BadRequest
	}

	response, status := h.Repository.POST.Create` + cfg.Entity + `(obj, txn)
	if status != pkgStatus.OK {
		return domain.` + cfg.Entity + `{}, status
	}

	txn.Commit()
	return response, status
}
`
}

// HandlerMainTemplate genera el agregador de handlers
func HandlerMainTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package ` + entityLower + `Handler

import (
	"` + cfg.Module + `/pkg/use_cases/handlers/` + entityLower + `Handler/get"
	"` + cfg.Module + `/pkg/use_cases/handlers/` + entityLower + `Handler/post"
)

type ` + entityPlural + `Handler struct {
	GET  get.Get` + entityPlural + `Handler
	POST post.Post` + entityPlural + `Handler
}

func (h *` + entityPlural + `Handler) New() {
	h.GET = get.Get` + entityPlural + `Handler{}
	h.POST = post.Post` + entityPlural + `Handler{}
}
`
}

// GetRouterTemplate genera el router GET
func GetRouterTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package get

import (
	"log"

	"` + cfg.Module + `/internal/data"
	"` + cfg.Module + `/pkg/use_cases/handlers/` + entityLower + `Handler"
	pkgHelper "github.com/Lorahmir2024/lorahmir_library/pkg/helpers"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
	"github.com/labstack/echo/v4"
)

type Get` + entityPlural + `Router struct {
	ConfigDb data.ConfigDb
	Handler  ` + entityLower + `Handler.` + entityPlural + `Handler
}

func (router Get` + entityPlural + `Router) Get` + entityPlural + `Router(c echo.Context) error {
	` + entityLower + `Token := c.Param("token")

	db, txn, err := router.ConfigDb.TransactionDb()
	defer db.Close()
	if err != nil {
		log.Println("Error: ", err.Error())
		return pkgHelper.ResponseCase(c, nil, pkgStatus.DBExecutionError)
	}

	router.Handler.New()

	response, status := router.Handler.GET.Get` + cfg.Entity + `Profile(` + entityLower + `Token, txn)

	return pkgHelper.ResponseCase(c, response, status)
}
`
}

// PostRouterTemplate genera el router POST
func PostRouterTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package post

import (
	"log"

	"` + cfg.Module + `/internal/data"
	"` + cfg.Module + `/pkg/domain"
	"` + cfg.Module + `/pkg/use_cases/handlers/` + entityLower + `Handler"
	pkgHelper "github.com/Lorahmir2024/lorahmir_library/pkg/helpers"
	pkgStatus "github.com/Lorahmir2024/lorahmir_library/pkg/domain/response"
	"github.com/labstack/echo/v4"
)

type Post` + entityPlural + `Router struct {
	ConfigDb data.ConfigDb
	Handler  ` + entityLower + `Handler.` + entityPlural + `Handler
}

func (router Post` + entityPlural + `Router) Create` + cfg.Entity + `(c echo.Context) error {
	db, txn, err := router.ConfigDb.TransactionDb()
	defer db.Close()
	if err != nil {
		log.Println("Error: ", err.Error())
		return pkgHelper.ResponseCase(c, nil, pkgStatus.DBExecutionError)
	}

	var obj domain.` + cfg.Entity + `
	if err := c.Bind(&obj); err != nil {
		return pkgHelper.ResponseCase(c, nil, pkgStatus.BadRequest)
	}

	router.Handler.New()

	response, status := router.Handler.POST.Create` + cfg.Entity + `(obj, txn)

	return pkgHelper.ResponseCase(c, response, status)
}
`
}

// GetRouterRoutesTemplate genera las rutas GET
func GetRouterRoutesTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package get

import (
	"` + cfg.Module + `/internal/data"
	"github.com/labstack/echo/v4"
)

func (router *Get` + entityPlural + `Router) InitializerGet(group *echo.Group, db data.ConfigDb) {
	router.ConfigDb = db
	group.GET("/` + entityLower + `/:token", router.Get` + entityPlural + `Router)
}
`
}

// PostRouterRoutesTemplate genera las rutas POST
func PostRouterRoutesTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package post

import (
	"` + cfg.Module + `/internal/data"
	"github.com/labstack/echo/v4"
)

func (router *Post` + entityPlural + `Router) InitializerPost(group *echo.Group, db data.ConfigDb) {
	router.ConfigDb = db
	group.POST("/` + entityLower + `", router.Create` + cfg.Entity + `)
}
`
}

// RouterMainTemplate genera el inicializador de rutas principal
func RouterMainTemplate(cfg config.Config) string {
	entityPlural := cfg.Entity + "s"
	entityLower := strings.ToLower(cfg.Entity)

	return `package ` + entityLower + `Router

import (
	"` + cfg.Module + `/internal/data"
	"` + cfg.Module + `/internal/server/routes/` + entityLower + `Router/get"
	"` + cfg.Module + `/internal/server/routes/` + entityLower + `Router/post"
	"github.com/labstack/echo/v4"
)

func Initializer` + entityPlural + `Router(group *echo.Group, db data.ConfigDb) {
	getObj := get.Get` + entityPlural + `Router{}
	getObj.InitializerGet(group, db)

	postObj := post.Post` + entityPlural + `Router{}
	postObj.InitializerPost(group, db)
}
`
}

// ServerAPITemplate genera internal/server/api.go
func ServerAPITemplate(cfg config.Config) string {
	entityLower := strings.ToLower(cfg.Entity)

	return `package server

import (
	"os"

	"` + cfg.Module + `/internal/data"
	"` + cfg.Module + `/internal/server/middlewares"
	"` + cfg.Module + `/internal/server/routes/` + entityLower + `Router"
	"github.com/labstack/echo/v4"
)

type Server struct {
	db data.DB
}

func (s Server) Start() {
	e := echo.New()

	middlewares.Cors(e)

	s.Routes(e)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	e.Logger.Fatal(e.Start(":" + port))
}

func (s Server) Routes(e *echo.Echo) {
	group := e.Group("/api/v1")

	s.db.New()

	if !s.db.CheckDb() {
		panic("Database connection failed")
	}

	` + entityLower + `Router.Initializer` + cfg.Entity + `sRouter(group, s.db.` + strings.Title(cfg.DB) + `DB)
}
`
}

// CorsMiddlewareTemplate genera el middleware de CORS
func CorsMiddlewareTemplate() string {
	return `package middlewares

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func Cors(e *echo.Echo) {
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"https://*", "http://*"},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAccessControlAllowMethods,
			echo.HeaderAuthorization,
		},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPut,
			http.MethodPost,
			http.MethodDelete,
			http.MethodOptions,
		},
	}))
}
`
}

// FormattersHelperTemplate genera el helper de formatters
func FormattersHelperTemplate() string {
	return `package formatters

import "strings"

func FormatStringToLowerAndTrim(s string) string {
	return strings.TrimSpace(strings.ToLower(s))
}

func FormatStringToLowerAndRemoveSpaces(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "")
}

func FormatStringTrim(s string) string {
	return strings.TrimSpace(s)
}
`
}

// ValidatorsHelperTemplate genera el helper de validators
func ValidatorsHelperTemplate() string {
	return `package validators

import "database/sql"

func StringOrEmpty(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func Int64OrZero(ni sql.NullInt64) int64 {
	if ni.Valid {
		return ni.Int64
	}
	return 0
}

func FloatOrZero(nf sql.NullFloat64) float64 {
	if nf.Valid {
		return nf.Float64
	}
	return 0.0
}

func BoolOrFalse(nb sql.NullBool) bool {
	if nb.Valid {
		return nb.Bool
	}
	return false
}
`
}

// EnvExampleTemplate genera el archivo .env-example
func EnvExampleTemplate(cfg config.Config) string {
	dbURL := "root:password@tcp(127.0.0.1:3306)/database_name"

	if cfg.DB == "postgres" {
		dbURL = "postgres://user:password@localhost:5432/database_name?sslmode=disable"
	} else if cfg.DB == "sqlite" {
		dbURL = "./database.db"
	}

	return `PORT=8080
DOMAIN_ALLOWED=http://localhost:3000
DATABASE_URL=` + dbURL + `
JWT_KEY=your_secret_key
JWT_EXPIRE_HOURS=24h
`
}

// GitignoreTemplate genera el archivo .gitignore
func GitignoreTemplate() string {
	return `# Binaries
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output
*.out

# Go workspace file
go.work

# Environment variables
.env

# IDE
.vscode/
.idea/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db
`
}

// ReadmeTemplate genera el README.md
func ReadmeTemplate(cfg config.Config) string {
	return `# ` + cfg.Entity + ` API

API REST para gestión de ` + strings.ToLower(cfg.Entity) + `s generada con gocrudgen.

## Estructura del Proyecto

` + "```" + `
.
├── cmd/
│   ├── main.go
│   └── config/
│       └── config.go
├── internal/
│   ├── data/
│   │   ├── db.go
│   │   ├── configDb.go
│   │   └── infrastructure/
│   │       └── ` + strings.ToLower(cfg.Entity) + `Repository/
│   └── server/
│       ├── api.go
│       ├── middlewares/
│       └── routes/
│           └── ` + strings.ToLower(cfg.Entity) + `Router/
└── pkg/
    ├── domain/
    │   └── ` + strings.ToLower(cfg.Entity) + `.go
    └── use_cases/
        ├── handlers/
        │   └── ` + strings.ToLower(cfg.Entity) + `Handler/
        └── helpers/
            ├── formatters/
            └── validators/
` + "```" + `

## Configuración

1. Copia el archivo ` + "`.env-example`" + ` a ` + "`.env`" + ` y configura las variables de entorno
2. Instala las dependencias: ` + "`go mod tidy`" + `
3. Ejecuta el servidor: ` + "`go run cmd/main.go`" + `

## Endpoints

### GET /api/v1/` + strings.ToLower(cfg.Entity) + `/:token
Obtiene el perfil de un ` + strings.ToLower(cfg.Entity) + ` por su token.

### POST /api/v1/` + strings.ToLower(cfg.Entity) + `
Crea un nuevo ` + strings.ToLower(cfg.Entity) + `.

#### Body
` + "```json" + `
{
  "name": "Example",
  "description": "Description"
}
` + "```" + `

## Stack Tecnológico

- Go 1.19+
- Echo v4 (Web Framework)
- ` + strings.Title(cfg.DB) + ` (Database)
- JWT Authentication
- Bcrypt (Password Hashing)
`
}
