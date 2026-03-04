# 🚀 Generic CRUD Implementation with bia-commons-go

Este template implementa el sistema de **CRUD genérico** completo de `bia-commons-go`, siguiendo las mejores prácticas de arquitectura limpia y DDD (Domain-Driven Design).

## 📋 Tabla de Contenidos

- [Arquitectura](#arquitectura)
- [Componentes Genéricos](#componentes-genéricos)
- [Implementación User](#implementación-user)
- [Búsqueda Avanzada](#búsqueda-avanzada)
- [Cómo Agregar Nuevas Entidades](#cómo-agregar-nuevas-entidades)

## 🏗️ Arquitectura

```
┌─────────────────────────────────────────────────────────┐
│                    Controller Layer                      │
│  (HTTP Handlers - Gin)                                  │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                    Service Layer                         │
│  (Business Logic - microservices/application/service)   │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                  Repository Layer                        │
│  (Data Access - orm/crud)                               │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                    Database                              │
│  (PostgreSQL with GORM)                                 │
└─────────────────────────────────────────────────────────┘
```

### Separación Domain/Model

```
Entity (Domain)  ←→  Model (Database)
    ↓                     ↓
Business Logic      GORM Mapping
```

## 🧩 Componentes Genéricos

### 1. orm/crud - Repository Genérico

```go
import "github.com/biaenergy/bia-commons-go/orm/crud"

// Interface genérica para CRUD
type CRUDRepository[E, PK any, M Model[E, PK]] interface {
    Create(ctx context.Context, entity E) (E, error)
    Update(ctx context.Context, entity E) (E, error)
    UpdateFields(ctx context.Context, id PK, fields map[string]any) (E, error)
    Delete(ctx context.Context, entity E) error
    FindByID(ctx context.Context, id PK) (E, error)
    FindAll(ctx context.Context) ([]E, error)
    Search(ctx context.Context, searchCriteria search.FiltersBodyPayload) (pagination.PaginatedResults[E], error)
}

// Crear instancia
repo := crud.NewCRUDRepository[UserEntity, int, *UserModel](db)
```

**Características:**
- ✅ CRUD completo automático
- ✅ Búsqueda con filtros dinámicos
- ✅ Paginación incluida
- ✅ Soft delete por defecto
- ✅ Tracing integrado

### 2. DefaultModel - Modelo Base

```go
import "github.com/biaenergy/bia-commons-go/orm/crud"

type UserModel struct {
    crud.DefaultModel  // Incluye todos los campos base
    
    // Campos específicos del dominio
    Email  string
    Name   string
    Active bool
}

// DefaultModel incluye:
// - ID        int
// - UUID      uuid.UUID
// - CreatedAt time.Time
// - UpdatedAt time.Time
// - DeletedAt gorm.DeletedAt
// - CreatedBy *string
// - UpdatedBy *string
// - DeletedBy *string
```

### 3. Model Interface

Todos los modelos deben implementar:

```go
type Model[T, PK any] interface {
    FromDomain(t T)      // Entity → Model
    ToDomain() T         // Model → Entity
    EmptyID() bool       // Verifica si es nuevo
    SetID(id PK)         // Establece el ID
}
```

### 4. orm/search - Búsqueda Avanzada

```go
import "github.com/biaenergy/bia-commons-go/orm/search"

// Operaciones disponibles
const (
    EqualOperation          = "eq"
    NotEqualOperation       = "neq"
    GreaterThanOperation    = "gt"
    GreaterEqualOperation   = "gte"
    LessThanOperation       = "lt"
    LessEqualOperation      = "lte"
    InOperation             = "in"
    NotInOperation          = "not_in"
    LikeOperation           = "like"
    NotLikeOperation        = "not_like"
    LikeIgnoreCaseOperation = "ilike"
    IsNullOperation         = "is_null"
    IsNotNullOperation      = "is_not_null"
)

// Opciones lógicas
const (
    AndOption = "AND"
    OrOption  = "OR"
)
```

### 5. orm/pagination - Paginación

```go
import "github.com/biaenergy/bia-commons-go/orm/pagination"

type PaginatedResults[E any] struct {
    Results  []E      `json:"results"`
    Metadata Metadata `json:"metadata"`
}

type Metadata struct {
    TotalRows int `json:"total_rows"`
    Limit     int `json:"limit"`
    Offset    int `json:"offset"`
}
```

## 💡 Implementación User

### 1. Entity (Domain)

```go
// internal/entities/user_entity.go
package entities

type UserEntity struct {
    ID        int
    UUID      uuid.UUID
    Email     string
    Name      string
    Active    bool
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt
    CreatedBy *string
    UpdatedBy *string
    DeletedBy *string
}
```

### 2. Model (Database)

```go
// internal/models/user.go
package models

type UserModel struct {
    crud.DefaultModel  // Campos base automáticos
    
    Email  string `gorm:"uniqueIndex;not null"`
    Name   string `gorm:"not null"`
    Active bool   `gorm:"default:true"`
}

func (UserModel) TableName() string {
    return "users"
}

func (m *UserModel) FromDomain(entity entities.UserEntity) {
    _ = copier.Copy(m, &entity)
}

func (m *UserModel) ToDomain() entities.UserEntity {
    var entity entities.UserEntity
    _ = copier.Copy(&entity, m)
    return entity
}
```

### 3. Repository

```go
// internal/repositories/user_repository.go
package repositories

type UserRepository interface {
    crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]
    
    // Métodos custom adicionales
    GetByEmail(ctx context.Context, email string) (entities.UserEntity, error)
    Count(ctx context.Context) (int64, error)
}

type userRepositoryImpl struct {
    crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepositoryImpl{
        CRUDRepository: crud.NewCRUDRepository[entities.UserEntity, int, *models.UserModel](db),
        db:             db,
    }
}

// Solo implementar métodos custom
func (r *userRepositoryImpl) GetByEmail(ctx context.Context, email string) (entities.UserEntity, error) {
    // Implementación custom...
}
```

### 4. Service

```go
// internal/services/user/user.go
package user

type UserService interface {
    Create(ctx context.Context, req request.CreateUserRequest) (entities.UserEntity, error)
    Update(ctx context.Context, id int, req request.UpdateUserRequest) (entities.UserEntity, error)
    Delete(ctx context.Context, id int) error
    GetByID(ctx context.Context, id int) (entities.UserEntity, error)
    GetAll(ctx context.Context, limit, offset int) ([]entities.UserEntity, int64, error)
    Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.UserEntity], error)
}

type userServiceImpl struct {
    repository    repositories.UserRepository
    cache         cacheV2.CacheService
    kafkaProducer *kafka.Client
}

func (s *userServiceImpl) Create(ctx context.Context, req request.CreateUserRequest) (entities.UserEntity, error) {
    entity := entities.UserEntity{
        Email:  req.Email,
        Name:   req.Name,
        Active: true,
    }
    
    // Usar CRUD genérico
    return s.repository.Create(ctx, entity)
}
```

## 🔍 Búsqueda Avanzada

### Endpoint de Búsqueda

```http
POST /api/v1/public-ms/users/search
Content-Type: application/json

{
  "filters": [
    {
      "field": "email",
      "value": "@example.com",
      "operation": "like",
      "option": "AND"
    },
    {
      "field": "active",
      "value": true,
      "operation": "eq",
      "option": "AND"
    },
    {
      "field": "created_at",
      "value": "2024-01-01",
      "operation": "gte",
      "option": "AND"
    }
  ],
  "paginate": {
    "limit": 20,
    "offset": 0,
    "sort": "created_at desc"
  }
}
```

### Ejemplos de Filtros

#### 1. Búsqueda por Email (LIKE)

```json
{
  "filters": [
    {
      "field": "email",
      "value": "%@gmail.com",
      "operation": "like"
    }
  ],
  "paginate": {
    "limit": 10,
    "offset": 0
  }
}
```

#### 2. Usuarios Activos Creados Recientemente

```json
{
  "filters": [
    {
      "field": "active",
      "value": true,
      "operation": "eq",
      "option": "AND"
    },
    {
      "field": "created_at",
      "value": "2024-01-01",
      "operation": "gte",
      "option": "AND"
    }
  ],
  "paginate": {
    "limit": 50,
    "offset": 0,
    "sort": "created_at desc"
  }
}
```

#### 3. Búsqueda con IN

```json
{
  "filters": [
    {
      "field": "id",
      "value": [1, 2, 3, 5, 8],
      "operation": "in"
    }
  ]
}
```

#### 4. Búsqueda con OR

```json
{
  "filters": [
    {
      "field": "email",
      "value": "admin@example.com",
      "operation": "eq",
      "option": "OR"
    },
    {
      "field": "email",
      "value": "support@example.com",
      "operation": "eq",
      "option": "OR"
    }
  ]
}
```

### Respuesta de Búsqueda

```json
{
  "results": [
    {
      "id": 1,
      "email": "user@example.com",
      "name": "John Doe",
      "active": true,
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "metadata": {
    "total_rows": 100,
    "limit": 10,
    "offset": 0
  }
}
```

## 🆕 Cómo Agregar Nuevas Entidades

### Paso 1: Crear Entity (Domain)

```go
// internal/entities/product_entity.go
package entities

type ProductEntity struct {
    ID          int
    UUID        uuid.UUID
    Name        string
    Description string
    Price       float64
    Stock       int
    CreatedAt   time.Time
    UpdatedAt   time.Time
    DeletedAt   gorm.DeletedAt
}
```

### Paso 2: Crear Model (Database)

```go
// internal/models/product.go
package models

import "github.com/biaenergy/bia-commons-go/orm/crud"

type ProductModel struct {
    crud.DefaultModel
    
    Name        string  `gorm:"not null"`
    Description string
    Price       float64 `gorm:"not null"`
    Stock       int     `gorm:"default:0"`
}

func (ProductModel) TableName() string {
    return "products"
}

func (m *ProductModel) FromDomain(e entities.ProductEntity) {
    copier.Copy(m, &e)
}

func (m *ProductModel) ToDomain() entities.ProductEntity {
    var e entities.ProductEntity
    copier.Copy(&e, m)
    return e
}
```

### Paso 3: Crear Repository

```go
// internal/repositories/product_repository.go
package repositories

import "github.com/biaenergy/bia-commons-go/orm/crud"

type ProductRepository interface {
    crud.CRUDRepository[entities.ProductEntity, int, *models.ProductModel]
    // Métodos custom si es necesario
}

type productRepositoryImpl struct {
    crud.CRUDRepository[entities.ProductEntity, int, *models.ProductModel]
    db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
    return &productRepositoryImpl{
        CRUDRepository: crud.NewCRUDRepository[entities.ProductEntity, int, *models.ProductModel](db),
        db:             db,
    }
}
```

### Paso 4: Crear Service

```go
// internal/services/product/product.go
package product

type ProductService interface {
    Create(ctx context.Context, req request.CreateProductRequest) (entities.ProductEntity, error)
    // ... otros métodos
    Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.ProductEntity], error)
}

type productServiceImpl struct {
    repository repositories.ProductRepository
}

func NewProductService(repo repositories.ProductRepository) ProductService {
    return &productServiceImpl{repository: repo}
}
```

### Paso 5: Crear Controller

```go
// internal/controllers/rest/product_controller.go
package rest

type ProductController struct {
    service product.ProductService
}

func (c *ProductController) Search(ginCtx *gin.Context) {
    ctx := contextBia.RequestContext(ginCtx)
    
    var filters search.FiltersBodyPayload
    ginCtx.ShouldBindJSON(&filters)
    
    result, err := c.service.Search(ctx, filters)
    // ... handle response
}
```

### Paso 6: Registrar en Router

```go
// pkg/router/router.go
products := publicGroup.Group("/products")
{
    products.POST("", cfg.ProductController.Create)
    products.POST("/search", cfg.ProductController.Search)
    products.GET("/:id", cfg.ProductController.GetByID)
    // ...
}
```

## 📊 Ventajas del Sistema Genérico

### ✅ Menos Código Boilerplate

**Antes (Manual):**
```go
// 172 líneas de código repetitivo
func (r *Repository) Create(ctx context.Context, user *models.User) error {
    result := r.db.WithContext(ctx).Create(user)
    if result.Error != nil {
        return fmt.Errorf("failed to create user: %w", result.Error)
    }
    return nil
}
// ... 7 métodos más similares
```

**Ahora (Genérico):**
```go
// 1 línea
crud.NewCRUDRepository[UserEntity, int, *UserModel](db)
// ¡Todos los métodos CRUD incluidos automáticamente!
```

### ✅ Búsqueda Avanzada Out-of-the-Box

```go
// Sin configuración adicional, obtienes:
- Filtros dinámicos (eq, neq, gt, lt, like, in, etc.)
- Paginación automática
- Ordenamiento flexible
- Operadores lógicos (AND/OR)
```

### ✅ Consistencia en Todo el Proyecto

```go
// Todos los repositorios siguen el mismo patrón
UserRepository
ProductRepository
OrderRepository
// ... todos con la misma interface base
```

### ✅ Separación Domain/Model

```go
// Entity: Lógica de negocio pura
type UserEntity struct {
    ID    int
    Email string
    Name  string
}

// Model: Detalles de persistencia
type UserModel struct {
    crud.DefaultModel  // UUID, timestamps, soft delete
    Email string `gorm:"uniqueIndex"`
    Name  string `gorm:"not null"`
}
```

### ✅ Extensibilidad

```go
// Extender con métodos custom es fácil
type UserRepository interface {
    crud.CRUDRepository[UserEntity, int, *UserModel]
    
    // Agregar métodos específicos
    GetByEmail(ctx context.Context, email string) (UserEntity, error)
    GetActiveUsers(ctx context.Context) ([]UserEntity, error)
}
```

## 🔧 Configuración

### Variables de Entorno

```bash
# PostgreSQL
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=template_db
POSTGRES_MIGRATIONS_PATH=file://./migrations

# Migraciones
RUN_MIGRATIONS=true  # Ejecutar migraciones automáticamente

# GORM
GORM_LOG_LEVEL=INFO  # SILENT, ERROR, WARN, INFO
GORM_DEBUG=false
```

## 📚 Referencias

- [bia-commons-go/orm/crud](https://github.com/biaenergy/bia-commons-go/tree/main/orm/crud)
- [bia-commons-go/orm/search](https://github.com/biaenergy/bia-commons-go/tree/main/orm/search)
- [bia-commons-go/orm/pagination](https://github.com/biaenergy/bia-commons-go/tree/main/orm/pagination)
- [GORM Documentation](https://gorm.io/)

## 🎯 Próximos Pasos

1. ✅ Implementar más entidades siguiendo el patrón
2. ✅ Agregar validaciones de negocio en Services
3. ✅ Implementar tests unitarios con mocks
4. ✅ Agregar más filtros custom si es necesario
5. ✅ Documentar endpoints en Swagger

---

**Nota**: Este sistema genérico está diseñado para proyectos empresariales que requieren consistencia, escalabilidad y mantenibilidad a largo plazo.
