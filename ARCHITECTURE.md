# Arquitectura del Generador

## Fundamentos Aplicados

### 1. Arquitectura por Capas (Layered Architecture)

El generador crea una estructura de 4 capas claramente separadas:

```
┌─────────────────────────────┐
│   HTTP Layer (Routes)       │  internal/server/routes
│   Maneja requests/responses │  - Recibe HTTP requests
│                             │  - Abre transacciones DB
│                             │  - Retorna responses
├─────────────────────────────┤
│   Use Case Layer (Handlers) │  pkg/use_cases/handlers
│   Lógica de negocio         │  - Validaciones
│                             │  - Transformaciones
│                             │  - Orquestación
├─────────────────────────────┤
│   Repository Layer          │  internal/data/infrastructure
│   Acceso a datos            │  - Queries SQL
│                             │  - Stored Procedures
│                             │  - Mapeo a dominio
├─────────────────────────────┤
│   Data Layer (DB)           │  internal/data
│   Conexiones y transacciones│  - Conexión DB
│                             │  - Transacciones
│                             │  - Pooling
└─────────────────────────────┘
```

### 2. Repository Pattern

Cada entidad tiene su repositorio con interfaces claramente definidas:

```go
// Interfaz (contrato)
type IGetEntityRepository interface {
    GetEntityProfile(token string, txn *sql.Tx) (domain.Entity, pkgStatus.Status)
}

// Implementación
type GetEntityRepository struct{}

func (repo GetEntityRepository) GetEntityProfile(token string, txn *sql.Tx) (domain.Entity, pkgStatus.Status) {
    // Lógica de acceso a datos
}
```

**Ventajas:**
- Abstracción de la fuente de datos
- Fácil testing (mockeable)
- Separación de responsabilidades

### 3. Handler Pattern (Use Cases)

Los handlers encapsulan casos de uso específicos:

```go
type GetEntityHandler struct {
    Repository entityRepository.EntityRepository
}

func (h GetEntityHandler) GetEntityProfile(token string, txn *sql.Tx) (domain.Entity, pkgStatus.Status) {
    defer txn.Rollback()  // Rollback por defecto
    h.Repository.New()

    // Validación
    if token == "" {
        return domain.Entity{}, pkgStatus.BadRequest
    }

    // Delegar a repositorio
    response, status := h.Repository.GET.GetEntityProfile(token, txn)

    if status != pkgStatus.OK {
        return domain.Entity{}, status
    }

    txn.Commit()  // Commit solo si todo OK
    return response, status
}
```

### 4. Segregación por Método HTTP

Cada método HTTP tiene su propia estructura:

```
entityRepository/
├── get/                    # Operaciones GET
│   ├── IGetEntityRepository.go
│   └── getEntityProfileRepository.go
├── post/                   # Operaciones POST
│   ├── IPostEntityRepository.go
│   └── createEntityRepository.go
└── entityRepository.go     # Agregador
```

## Flujo de Datos Completo

### Ejemplo: GET /api/v1/product/:token

```
1. CLIENT REQUEST
   GET /api/v1/product/abc123

2. ROUTER LAYER (internal/server/routes/productRouter/get/mainGet.go)
   func (router GetProductsRouter) GetProductsRouter(c echo.Context) error
   ├── Extrae token del parámetro: c.Param("token")
   ├── Abre transacción DB: router.ConfigDb.TransactionDb()
   └── Delega a handler

3. HANDLER LAYER (pkg/use_cases/handlers/productHandler/get/getProductProfileHandler.go)
   func (h GetProductsHandler) GetProductProfile(token string, txn *sql.Tx)
   ├── Inicializa repositorio: h.Repository.New()
   ├── Valida entrada: if token == ""
   ├── Delega a repositorio
   └── Retorna producto

4. REPOSITORY LAYER (internal/data/infrastructure/productRepository/get/getProductProfileRepository.go)
   func (repo GetProductsRepository) GetProductProfile(token string, txn *sql.Tx)
   ├── Prepara query: txn.Prepare("SELECT * FROM products WHERE product_token = ?")
   ├── Ejecuta query
   ├── Scannea resultados → domain.Product
   └── Retorna objeto

5. DATA LAYER (internal/data/configDb.go)
   func (db MysqlDB) TransactionDb()
   ├── Abre conexión: sql.Open("mysql", DATABASE_URL)
   ├── Inicia transacción: db.Begin()
   └── Maneja commits/rollbacks

6. RESPONSE
   HTTP 200 { "product_id": 1, "name": "Product", ... }
```

## Patrones de Código

### 1. Manejo de Transacciones

```go
// En routers
db, txn, err := router.ConfigDb.TransactionDb()
defer db.Close()
if err != nil {
    return pkgHelper.ResponseCase(c, nil, pkgStatus.DBExecutionError)
}

// En handlers
defer txn.Rollback()  // Por defecto rollback

// ... lógica ...

txn.Commit()  // Commit explícito al final
```

### 2. Validación Temprana

```go
// Validar ANTES de operaciones DB
obj.Name = formatters.FormatStringToLowerAndTrim(obj.Name)

if obj.Name == "" {
    return domain.Entity{}, pkgStatus.BadRequest
}
```

### 3. Factory/Initializer Pattern

```go
func (h *EntityHandler) New() {
    h.GET = get.GetEntityHandler{}
    h.POST = post.PostEntityHandler{}
}

func (repo *EntityRepository) New() {
    repo.GET = get.GetEntityRepository{}
    repo.POST = post.PostEntityRepository{}
}
```

### 4. Dependency Injection

```go
// Las dependencias se pasan al struct
type GetEntityRouter struct {
    ConfigDb data.ConfigDb
    Handler  entityHandler.EntityHandler
}

// Se inicializa al crear la instancia
router := get.GetEntityRouter{ConfigDb: db}
```

## Helpers Implementados

### Formatters
- `FormatStringToLowerAndTrim`: Normaliza strings (minúsculas + trim)
- `FormatStringToLowerAndRemoveSpaces`: Quita espacios
- `FormatStringTrim`: Solo trim

### Validators
- `StringOrEmpty`: Maneja sql.NullString
- `Int64OrZero`: Maneja sql.NullInt64
- `FloatOrZero`: Maneja sql.NullFloat64
- `BoolOrFalse`: Maneja sql.NullBool

## Middlewares

### CORS
Configurado para permitir:
- Cualquier origen HTTP/HTTPS
- Headers: Authorization, Content-Type, Accept, etc.
- Métodos: GET, POST, PUT, DELETE, OPTIONS

## Sistema de Respuestas

Utiliza la librería `lorahmir_library` para:
- Status codes estandarizados
- Respuestas centralizadas con `pkgHelper.ResponseCase`
- Códigos de error específicos (DBInitError, DBQueryError, etc.)

## Convenciones de Código

| Elemento | Convención | Ejemplo |
|----------|-----------|---------|
| Structs | PascalCase | `GetEntityHandler` |
| Interfaces | I + PascalCase | `IGetEntityRepository` |
| Métodos públicos | PascalCase | `GetEntityProfile` |
| Variables privadas | camelCase | `entityToken` |
| JSON tags | snake_case | `entity_token` |
| Archivos | camelCase | `getEntityProfile.go` |
| Paquetes | lowercase | `handlers`, `repositories` |

## Configuración

### Variables de Entorno (.env)
```env
PORT=8080                           # Puerto del servidor
DOMAIN_ALLOWED=http://localhost:3000  # Dominio permitido
DATABASE_URL=root:pass@tcp(...)/db  # URL de conexión DB
JWT_KEY=secret                      # Clave JWT (futuro)
JWT_EXPIRE_HOURS=24h                # Expiración JWT (futuro)
```

### Base de Datos Soportadas
- MySQL: `github.com/go-sql-driver/mysql`
- PostgreSQL: `github.com/lib/pq`
- SQLite: `github.com/mattn/go-sqlite3`

## Extensibilidad

### Agregar nuevo método HTTP (PUT, DELETE)

1. Crear carpeta `put/` o `delete/` en:
   - `internal/data/infrastructure/entityRepository/`
   - `pkg/use_cases/handlers/entityHandler/`
   - `internal/server/routes/entityRouter/`

2. Seguir el mismo patrón:
   - Interfaz en cada capa
   - Implementación
   - Agregador en archivo principal

### Agregar nueva entidad

Ejecutar el generador nuevamente:
```bash
gocrudgen -entity="NewEntity" -table="new_entities" -db="mysql"
```

## Diferencias con el Template Original

El generador simplifica algunas partes pero mantiene la esencia:

1. **No incluye JWT helpers completos** - Se pueden agregar manualmente
2. **No incluye hashing de contraseñas** - Se puede agregar si la entidad es User
3. **Queries directos en lugar de Stored Procedures** - Más portable entre DBs
4. **Modelo de dominio simplificado** - Campos básicos, se pueden extender


Esta arquitectura garantiza:
- ✓ Escalabilidad
- ✓ Mantenibilidad
- ✓ Testabilidad
- ✓ Separación de responsabilidades
- ✓ Código limpio y organizado
