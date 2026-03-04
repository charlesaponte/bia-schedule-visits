# 🚀 BIA Go Template MVC

Plantilla de backend en Go con arquitectura MVC limpia, integrando `bia-commons-go` para funcionalidades comunes y genéricas.

## 📋 Características

- ✅ **Arquitectura MVC Limpia**: Separación clara de responsabilidades
- ✅ **CRUD Genérico**: Implementación basada en `bia-commons-go/orm/crud`
- ✅ **Domain-Driven Design**: Separación entre Entity (dominio) y Model (base de datos)
- ✅ **Búsqueda Avanzada**: Filtros dinámicos con `bia-commons-go/orm/search`
- ✅ **Paginación Automática**: Sistema de paginación integrado
- ✅ **Caché con Redis**: Sistema de caché genérico
- ✅ **Eventos con Kafka**: Publicación de eventos de dominio
- ✅ **Tracing Distribuido**: DataDog APM integrado
- ✅ **Tests Completos**: 80%+ de cobertura con mocks automáticos
- ✅ **Hot Reload**: Desarrollo con Air
- ✅ **Docker Ready**: Docker Compose para desarrollo local
- ✅ **Migraciones Automáticas**: Manejo automático con `bia-commons-go`

## 🏗️ Estructura del Proyecto

```
.
├── cmd/api/                    # Punto de entrada de la aplicación
│   └── main.go
├── config/                     # Configuración de la aplicación
│   └── config.go
├── internal/
│   ├── controllers/rest/       # Controladores HTTP (Gin)
│   │   └── user_controller.go
│   ├── entities/              # Entidades de dominio
│   │   ├── user_entity.go     # Entidad pura (dominio)
│   │   ├── request/           # DTOs de entrada
│   │   └── response/          # DTOs de salida
│   ├── services/user/         # Lógica de negocio
│   │   ├── user.go
│   │   └── user_test.go       # Tests unitarios
│   ├── repositories/          # Acceso a datos
│   │   ├── user_repository.go # CRUD genérico + métodos custom
│   │   └── user_repository_test.go
│   ├── models/                # Modelos GORM (base de datos)
│   │   └── user.go            # Embeds crud.DefaultModel
│   ├── mappers/               # Conversión entre capas
│   │   └── user_mapper.go
│   └── errors/                # Errores personalizados
│       └── errors.go
├── pkg/router/                # Configuración del router
│   └── router.go              # Usa bia-commons-go/gin
├── migrations/                # Migraciones SQL
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
├── mocks/                     # Mocks generados (mockery)
│   ├── mock_UserRepository.go
│   └── mock_UserService.go
├── docs/                      # Documentación Swagger (generada)
├── .air.toml                  # Configuración de hot reload
├── docker-compose.yml         # Servicios de desarrollo
├── Dockerfile                 # Imagen de producción
├── Dockerfile.dev            # Imagen de desarrollo
├── Makefile                   # Comandos de desarrollo
├── GENERIC_CRUD.md           # 📚 Guía del CRUD genérico
├── CUSTOM_REPOSITORY_PATTERNS.md  # 📚 Patrones custom
├── EXAMPLES.md               # 📚 Ejemplos prácticos
└── TEST_COVERAGE.md          # 📊 Reporte de tests
```

## 🚀 Quick Start

### 1. Clonar y Configurar

```bash
# Clonar el template
git clone https://github.com/biaenergy/bia-go-template-mvc.git
cd bia-go-template-mvc

# Copiar variables de entorno
cp .env.example .env

# Instalar dependencias
go mod download

# Instalar herramientas de desarrollo
make install-tools
```

### 2. Levantar Servicios de Desarrollo

```bash
# Iniciar PostgreSQL, Redis y Kafka
make docker-up

# La aplicación migrará la base de datos automáticamente
```

### 3. Ejecutar la Aplicación

```bash
# Desarrollo con hot reload
make dev

# O ejecutar directamente
make run
```

La API estará disponible en `http://localhost:8080`

## 📚 Documentación Detallada

| Documento | Descripción |
|-----------|-------------|
| [GENERIC_CRUD.md](./GENERIC_CRUD.md) | Guía completa del sistema CRUD genérico de `bia-commons-go` |
| [CUSTOM_REPOSITORY_PATTERNS.md](./CUSTOM_REPOSITORY_PATTERNS.md) | 12 patrones para métodos custom en repositorios |
| [EXAMPLES.md](./EXAMPLES.md) | Ejemplos prácticos de uso |
| [TEST_COVERAGE.md](./TEST_COVERAGE.md) | Reporte y guía de testing |

## 🔧 Arquitectura y Patrones

### Flujo de Datos

```
HTTP Request
    ↓
Controller (REST)
    ↓
Service (Lógica de Negocio)
    ↓
Repository (Acceso a Datos)
    ↓
Database (PostgreSQL)
```

### Separación Entity vs Model

```go
// Entity (Dominio) - Sin dependencias de GORM
type UserEntity struct {
    ID        int
    UUID      uuid.UUID
    Email     string
    Name      string
    Active    bool
    // ... timestamps
}

// Model (Base de Datos) - Con GORM
type UserModel struct {
    crud.DefaultModel  // ID, UUID, timestamps, soft delete, audit
    Email  string `gorm:"uniqueIndex;not null"`
    Name   string `gorm:"not null"`
    Active bool   `gorm:"default:true"`
}

// Conversión
func (m *UserModel) ToDomain() UserEntity { /* ... */ }
func (m *UserModel) FromDomain(e UserEntity) { /* ... */ }
```

### CRUD Genérico

```go
// Repository embeds CRUD genérico
type UserRepository interface {
    crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]
    
    // + métodos custom
    GetByEmail(ctx context.Context, email string) (entities.UserEntity, error)
    GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error)
}
```

## 🧪 Testing

### Ejecutar Tests

```bash
# Todos los tests
make test

# Tests con cobertura
make test-coverage

# Tests de un módulo
go test ./internal/services/user -v -cover
```

### Generar Mocks

```bash
# Regenerar todos los mocks
make mock
```

### Cobertura Actual

- **Mappers**: 100% ✅
- **Services**: 86.8% ✅
- **Repositories**: 80% ✅

Ver [TEST_COVERAGE.md](./TEST_COVERAGE.md) para más detalles.

## 🛠️ Comandos Disponibles

```bash
make help              # Ver todos los comandos disponibles
make run               # Ejecutar la aplicación
make dev               # Ejecutar con hot reload
make build             # Compilar la aplicación
make test              # Ejecutar tests
make test-coverage     # Tests con cobertura HTML
make lint              # Ejecutar linter
make swagger           # Generar documentación Swagger
make mock              # Generar mocks
make docker-up         # Levantar servicios (PostgreSQL, Redis, Kafka)
make docker-down       # Detener servicios
make migrate-info      # Información sobre migraciones
make clean             # Limpiar artefactos
```

## 🔌 Integraciones

### bia-commons-go

Este template utiliza extensivamente `bia-commons-go` para:

- **PostgreSQL**: `bia-commons-go/postgresql/v2` (con migraciones automáticas)
- **Redis**: `bia-commons-go/redis/v2` + `bia-commons-go/cache/v2`
- **Kafka**: `bia-commons-go/kafka`
- **Router**: `bia-commons-go/gin` (con middlewares estándar)
- **CRUD Genérico**: `bia-commons-go/orm/crud`
- **Búsqueda**: `bia-commons-go/orm/search`
- **Paginación**: `bia-commons-go/orm/pagination`
- **Contexto**: `bia-commons-go/context`
- **Tracing**: `bia-commons-go/tracing`
- **Errores**: `bia-commons-go/gin/errors`

**Versión actual**: `v1.23.0`

⚠️ **Importante**: Siempre usa la última versión de `bia-commons-go` disponible.

### Servicios Externos

- **PostgreSQL**: Base de datos principal
- **Redis**: Caché y sesiones
- **Kafka**: Event streaming
- **DataDog**: APM y tracing

## 🌱 Crear una Nueva Entidad

### 1. Crear Model (Base de Datos)

```go
// internal/models/product.go
type ProductModel struct {
    crud.DefaultModel
    Name  string  `gorm:"not null"`
    Price float64 `gorm:"not null"`
}

func (ProductModel) TableName() string { return "products" }
func (m *ProductModel) ToDomain() entities.ProductEntity { /* ... */ }
func (m *ProductModel) FromDomain(e entities.ProductEntity) { /* ... */ }
```

### 2. Crear Entity (Dominio)

```go
// internal/entities/product_entity.go
type ProductEntity struct {
    ID    int
    UUID  uuid.UUID
    Name  string
    Price float64
    // ... timestamps
}
```

### 3. Crear Repository

```go
// internal/repositories/product_repository.go
type ProductRepository interface {
    crud.CRUDRepository[entities.ProductEntity, int, *models.ProductModel]
    // + métodos custom si necesitas
}

func NewProductRepository(db *gorm.DB) ProductRepository {
    return &productRepositoryImpl{
        CRUDRepository: crud.NewCRUDRepository[entities.ProductEntity, int, *models.ProductModel](db),
        db:             db,
    }
}
```

### 4. Crear Service

```go
// internal/services/product/product.go
type ProductService interface {
    Create(ctx context.Context, req request.CreateProductRequest) (entities.ProductEntity, error)
    Update(ctx context.Context, id int, req request.UpdateProductRequest) (entities.ProductEntity, error)
    Delete(ctx context.Context, id int) error
    GetByID(ctx context.Context, id int) (entities.ProductEntity, error)
    Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.ProductEntity], error)
}
```

### 5. Crear Controller

```go
// internal/controllers/rest/product_controller.go
type ProductController struct {
    service product.ProductService
}

func (c *ProductController) Create(ginCtx *gin.Context) { /* ... */ }
func (c *ProductController) GetByID(ginCtx *gin.Context) { /* ... */ }
func (c *ProductController) Search(ginCtx *gin.Context) { /* ... */ }
// ...
```

### 6. Crear Migración

```sql
-- migrations/000002_create_products_table.up.sql
CREATE TABLE IF NOT EXISTS products (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    deleted_by VARCHAR(255)
);
```

### 7. Registrar Rutas

```go
// pkg/router/router.go
products := publicGroup.Group("/products")
{
    products.POST("", productController.Create)
    products.GET("", productController.GetAll)
    products.GET("/:id", productController.GetByID)
    products.POST("/search", productController.Search)
    products.PUT("/:id", productController.Update)
    products.DELETE("/:id", productController.Delete)
}
```

Ver [EXAMPLES.md](./EXAMPLES.md) para ejemplos completos.

## 🔒 Variables de Entorno

```env
# App
APP_NAME=bia-go-template-mvc
APP_VERSION=1.0.0
APP_ENV=development

# Server
PORT=8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=template_db
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSL_MODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Kafka
KAFKA_BROKERS=localhost:9092

# Migraciones (opcional)
RUN_MIGRATIONS=true  # Default: true
```

## 📖 API Endpoints

### Health Check

```bash
GET /health
```

### Users CRUD

```bash
# Crear usuario
POST /api/v1/users
Content-Type: application/json
{
  "email": "user@example.com",
  "name": "John Doe"
}

# Listar usuarios (con paginación)
GET /api/v1/users?limit=10&offset=0

# Buscar usuarios (con filtros)
POST /api/v1/users/search
Content-Type: application/json
{
  "filters": [
    {
      "field": "email",
      "value": "example.com",
      "operation": "contains"
    },
    {
      "field": "active",
      "value": true,
      "operation": "eq"
    }
  ],
  "sorts": [
    {
      "field": "created_at",
      "order": "desc"
    }
  ],
  "limit": 10,
  "offset": 0
}

# Obtener usuario por ID
GET /api/v1/users/:id

# Actualizar usuario
PUT /api/v1/users/:id
Content-Type: application/json
{
  "name": "Jane Doe",
  "active": false
}

# Eliminar usuario (soft delete)
DELETE /api/v1/users/:id
```

## 📝 Mejores Prácticas

1. **Siempre usa la última versión de `bia-commons-go`**
   ```bash
   go get -u github.com/biaenergy/bia-commons-go
   ```

2. **Prioriza lo genérico de `bia-commons-go`**
   - Usa `crud.CRUDRepository` para operaciones CRUD
   - Usa `search.FiltersBodyPayload` para búsquedas
   - Usa `pagination.PaginatedResults` para paginación

3. **Separa Entity (dominio) de Model (BD)**
   - Entity: Lógica de negocio pura
   - Model: Anotaciones GORM, embeds `crud.DefaultModel`

4. **Métodos custom solo cuando sea necesario**
   - Si CRUD genérico no cubre tu caso de uso
   - Ver [CUSTOM_REPOSITORY_PATTERNS.md](./CUSTOM_REPOSITORY_PATTERNS.md)

5. **Escribe tests para todo el código nuevo**
   - Usa mocks generados con mockery
   - Objetivo: 80%+ de cobertura

6. **Usa contexto para tracing**
   ```go
   ctx := contextBia.RequestContext(ginCtx)
   ctx, span := tracing.StartSpan(ctx, "operation.name")
   defer span.End()
   ```

7. **Maneja errores con tipos personalizados**
   ```go
   // internal/errors/errors.go
   var ErrResourceNotFound = errors.New("resource not found")
   
   // Mapeo a HTTP
   func MapAPIError(err error) *commonsApiErrors.APIError {
       switch err {
       case ErrResourceNotFound:
           return commonsApiErrors.NewResourceNotFound("...")
       // ...
       }
   }
   ```

## 🤝 Contribuir

1. Fork el proyecto
2. Crea una rama feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

Ver [CONTRIBUTING.md](./CONTRIBUTING.md) para más detalles.

## 📄 Licencia

Este proyecto está bajo la Licencia MIT. Ver [LICENSE](./LICENSE) para más información.

## 📞 Soporte

- 📧 Email: dev@biaenergy.com
- 📚 Documentación: [bia-commons-go](https://github.com/biaenergy/bia-commons-go)
- 🐛 Issues: [GitHub Issues](https://github.com/biaenergy/bia-go-template-mvc/issues)

---

**Hecho con ❤️ por el equipo de BIA Energy**
