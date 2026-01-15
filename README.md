# gocrudgen - Generador de APIs REST con Go

Generador de proyectos Go que implementa una arquitectura por capas completa siguiendo las mejores prácticas de desarrollo backend.

## Características

- **Arquitectura por capas**: Separación clara entre dominio, casos de uso, repositorios y presentación
- **Patrón Repository**: Abstracción de acceso a datos
- **Echo Framework**: Framework web de alto rendimiento
- **Soporte multi-base de datos**: MySQL, PostgreSQL y SQLite
- **CORS configurado**: Middleware incluido
- **Helpers útiles**: Formatters, validators y más
- **Transacciones DB**: Manejo automático con rollback/commit
- **Estructura escalable**: Segregación por métodos HTTP (GET/POST)

## Instalación

```bash
go install github.com/FabriOrtiz40/gocrudgen@latest
```

O clona el repositorio:

```bash
git clone https://github.com/FabriOrtiz40/gocrudgen.git
cd gocrudgen
go build
```

## Uso

### Modo interactivo

```bash
gocrudgen
```

El CLI te solicitará:
- **Module**: Nombre del módulo Go (ej: `github.com/miusuario/miapi`)
- **Directory**: Directorio donde crear el proyecto (ej: `../miapi`)
- **Entity**: Nombre de la entidad en CamelCase (ej: `Product`, `User`)
- **Table**: Nombre de la tabla en la BD (ej: `products`, `users`)
- **Database**: Tipo de base de datos (`mysql`, `postgres`, `sqlite`)

### Modo con flags

```bash
gocrudgen \
  -module="github.com/miusuario/productapi" \
  -dir="../productapi" \
  -entity="Product" \
  -table="products" \
  -db="mysql"
```

## Estructura del Proyecto Generado

```
miapi/
├── cmd/
│   ├── main.go                      # Entry point
│   └── config/
│       └── config.go                # Carga de variables de entorno
├── internal/                        # Código privado
│   ├── data/                        # Capa de datos
│   │   ├── db.go                    # Interfaz DB
│   │   ├── configDb.go              # Configuración y conexión
│   │   └── infrastructure/
│   │       └── entityRepository/    # Repositorios por entidad
│   │           ├── get/             # Operaciones GET
│   │           ├── post/            # Operaciones POST
│   │           └── entityRepository.go
│   └── server/                      # Capa HTTP
│       ├── api.go                   # Servidor Echo
│       ├── middlewares/
│       │   └── cores.go             # CORS
│       └── routes/
│           └── entityRouter/        # Rutas por entidad
│               ├── get/
│               ├── post/
│               └── entityRouter.go
└── pkg/                             # Código exportable
    ├── domain/
    │   └── entity.go                # Modelo de dominio
    └── use_cases/
        ├── handlers/                # Lógica de negocio
        │   └── entityHandler/
        │       ├── get/
        │       ├── post/
        │       └── entityHandler.go
        └── helpers/
            ├── formatters/          # Utilidades de formato
            └── validators/          # Validadores SQL null types
```

## Flujo de Arquitectura

```
HTTP Request
     ↓
┌─────────────────────────────────┐
│  Router (internal/server/routes) │  ← Recibe request, abre transacción
└─────────────────────────────────┘
     ↓
┌─────────────────────────────────┐
│  Handler (pkg/use_cases/handlers)│  ← Lógica de negocio, validación
└─────────────────────────────────┘
     ↓
┌─────────────────────────────────┐
│  Repository (internal/data/...)  │  ← Acceso a base de datos
└─────────────────────────────────┘
     ↓
HTTP Response
```

## Endpoints Generados

### GET /api/v1/{entity}/:token
Obtiene un registro por su token.

**Response:**
```json
{
  "entity_id": 1,
  "entity_token": "abc123",
  "name": "Example",
  "description": "Description",
  "created_at": "2024-01-01",
  "active": true
}
```

### POST /api/v1/{entity}
Crea un nuevo registro.

**Request:**
```json
{
  "name": "Example",
  "description": "Description"
}
```

**Response:**
```json
{
  "entity_id": 1,
  "entity_token": "abc123",
  "name": "Example",
  "description": "Description"
}
```

## Configuración

Después de generar el proyecto:

1. **Copia las variables de entorno:**
   ```bash
   cp .env-example .env
   ```

2. **Configura el archivo `.env`:**
   ```env
   PORT=8080
   DOMAIN_ALLOWED=http://localhost:3000
   DATABASE_URL=root:password@tcp(127.0.0.1:3306)/database_name
   JWT_KEY=your_secret_key
   JWT_EXPIRE_HOURS=24h
   ```

3. **Instala dependencias:**
   ```bash
   go mod tidy
   ```

4. **Ejecuta el servidor:**
   ```bash
   go run cmd/main.go
   ```

## Patrones Implementados

### 1. Repository Pattern
Cada entidad tiene su repositorio con operaciones separadas por método HTTP.

```go
// Interfaz
type IGetEntityRepository interface {
    GetEntityProfile(token string, txn *sql.Tx) (domain.Entity, pkgStatus.Status)
}

// Implementación
func (repo GetEntityRepository) GetEntityProfile(...) {...}
```

### 2. Handler Pattern (Use Cases)
Los handlers encapsulan la lógica de negocio.

```go
func (h GetEntityHandler) GetEntityProfile(token string, txn *sql.Tx) {
    defer txn.Rollback()  // Rollback por defecto

    // Validación
    if token == "" {
        return domain.Entity{}, pkgStatus.BadRequest
    }

    // Delegar a repositorio
    response, status := h.Repository.GET.GetEntityProfile(token, txn)

    txn.Commit()  // Commit solo si todo OK
    return response, status
}
```

### 3. Dependency Injection
Las dependencias se pasan a través de structs.

```go
type GetEntityRouter struct {
    ConfigDb data.ConfigDb
    Handler  entityHandler.EntityHandler
}
```

### 4. Segregación por Método HTTP
Cada método HTTP (GET, POST, PUT, DELETE) tiene su propia carpeta con:
- Interfaz
- Implementación
- Tests (futuro)

## Helpers Incluidos

### Formatters
```go
formatters.FormatStringToLowerAndTrim("  HELLO  ")  // "hello"
formatters.FormatStringToLowerAndRemoveSpaces("Hello World")  // "helloworld"
```

### Validators
```go
validators.StringOrEmpty(sqlNullString)  // "" si NULL
validators.Int64OrZero(sqlNullInt64)     // 0 si NULL
validators.BoolOrFalse(sqlNullBool)      // false si NULL
```

## Extensión del Proyecto

### Agregar nuevo endpoint GET

1. **Agregar método en interfaz del repositorio:**
   ```go
   // internal/data/infrastructure/entityRepository/get/IGetEntityRepository.go
   type IGetEntityRepository interface {
       GetEntityById(id int64, txn *sql.Tx) (domain.Entity, pkgStatus.Status)
   }
   ```

2. **Implementar en repositorio:**
   ```go
   // internal/data/infrastructure/entityRepository/get/getEntityByIdRepository.go
   func (repo GetEntityRepository) GetEntityById(id int64, txn *sql.Tx) {...}
   ```

3. **Agregar en handler:**
   ```go
   // pkg/use_cases/handlers/entityHandler/get/getEntityByIdHandler.go
   func (h GetEntityHandler) GetEntityById(id int64, txn *sql.Tx) {...}
   ```

4. **Agregar ruta:**
   ```go
   // internal/server/routes/entityRouter/get/routes.go
   group.GET("/entity/:id", router.GetEntityById)
   ```

## Dependencias

- [Echo v4](https://echo.labstack.com/) - Web framework
- [godotenv](https://github.com/joho/godotenv) - Variables de entorno
- [lorahmir_library](https://github.com/Lorahmir2024/lorahmir_library) - Helpers y status codes
- Drivers de BD:
  - MySQL: `github.com/go-sql-driver/mysql`
  - PostgreSQL: `github.com/lib/pq`
  - SQLite: `github.com/mattn/go-sqlite3`

## Convenciones

- **Structs**: PascalCase (`GetEntityHandler`)
- **Interfaces**: Prefijo "I" + PascalCase (`IGetEntityRepository`)
- **Métodos**: PascalCase (`GetEntityProfile`)
- **Variables**: camelCase (`entityToken`)
- **JSON tags**: snake_case (`entity_token`)
- **Archivos**: camelCase (`getEntityProfile.go`)

## Stack Tecnológico

- Go 1.19+
- Echo v4 (Framework web)
- SQL Database (MySQL, PostgreSQL, SQLite)
- Arquitectura por capas
- Repository Pattern
- Dependency Injection

## Licencia

MIT

## Autor

Fabrizio Ortiz - [@FabriOrtiz40](https://github.com/FabriOrtiz40)
 tomo como referencia a api de (https://github.com/gianca1994)

## Contribuciones

Las contribuciones son bienvenidas. Por favor, abre un issue o pull request
