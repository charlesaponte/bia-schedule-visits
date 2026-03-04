# 📖 Ejemplos de Uso - Template MVC

Ejemplos prácticos de cómo usar el template con CRUD genérico y métodos custom.

## 🚀 Quick Start

### 1. Usar CRUD Genérico (Ya Incluido)

```go
// El repositorio ya tiene estos métodos automáticamente:
user, err := userRepo.Create(ctx, userEntity)
user, err := userRepo.FindByID(ctx, 1)
users, err := userRepo.FindAll(ctx)
user, err := userRepo.Update(ctx, userEntity)
err := userRepo.Delete(ctx, userEntity)

// Búsqueda avanzada con filtros
result, err := userRepo.Search(ctx, filters)
```

### 2. Usar Métodos Custom (Ejemplos Implementados)

```go
// Buscar por email
user, err := userRepo.GetByEmail(ctx, "user@example.com")

// Obtener usuarios activos
activeUsers, err := userRepo.GetActiveUsers(ctx, 10)

// Buscar por dominio de email
gmailUsers, err := userRepo.FindByEmailDomain(ctx, "gmail.com")

// Contar por estado
count, err := userRepo.CountByStatus(ctx, true)

// Actualizar solo el estado
err := userRepo.UpdateStatus(ctx, 1, false)

// Actualizar múltiples usuarios
err := userRepo.BulkUpdateStatus(ctx, []int{1,2,3}, true)

// Usuarios creados después de una fecha
users, err := userRepo.GetUsersCreatedAfter(ctx, "2024-01-01", 50)
```

## 📝 Ejemplos Completos

### Ejemplo 1: Crear Usuario con Validación

```go
// En el Service
func (s *userServiceImpl) Create(ctx context.Context, req request.CreateUserRequest) (entities.UserEntity, error) {
    // 1. Validar que el email no exista (método custom)
    existing, err := s.repository.GetByEmail(ctx, req.Email)
    if err == nil && existing.ID > 0 {
        return entities.UserEntity{}, errors.ErrUserEmailExists
    }
    
    // 2. Crear entity
    entity := entities.UserEntity{
        Email:  req.Email,
        Name:   req.Name,
        Active: true,
    }
    
    // 3. Usar CRUD genérico para crear
    created, err := s.repository.Create(ctx, entity)
    if err != nil {
        return entities.UserEntity{}, err
    }
    
    // 4. Cache y eventos
    s.cache.SetGeneric(ctx, fmt.Sprintf("user:%d", created.ID), created, 5*time.Minute)
    go s.publishEvent(ctx, "user.created", created)
    
    return created, nil
}
```

### Ejemplo 2: Búsqueda Avanzada con Filtros

```go
// Request HTTP
POST /api/v1/public-ms/users/search
{
  "filters": [
    {
      "field": "email",
      "value": "%@gmail.com",
      "operation": "like",
      "option": "AND"
    },
    {
      "field": "active",
      "value": true,
      "operation": "eq"
    }
  ],
  "paginate": {
    "limit": 20,
    "offset": 0,
    "sort": "created_at desc"
  }
}

// En el Controller
func (c *UserController) Search(ginCtx *gin.Context) {
    ctx := contextBia.RequestContext(ginCtx)
    
    var filters search.FiltersBodyPayload
    ginCtx.ShouldBindJSON(&filters)
    
    // Usar CRUD genérico
    result, err := c.service.Search(ctx, filters)
    if err != nil {
        // handle error
    }
    
    ginCtx.JSON(200, result)
}
```

### Ejemplo 3: Actualizar Estado en Batch

```go
// En el Service
func (s *userServiceImpl) DeactivateUsers(ctx context.Context, userIDs []int) error {
    // Usar método custom de bulk update
    if err := s.repository.BulkUpdateStatus(ctx, userIDs, false); err != nil {
        return err
    }
    
    // Invalidar cache de cada usuario
    for _, id := range userIDs {
        s.cache.Delete(ctx, fmt.Sprintf("user:%d", id))
    }
    
    // Publicar evento
    go s.publishBulkEvent(ctx, "users.deactivated", userIDs)
    
    return nil
}
```

### Ejemplo 4: Obtener Usuarios Activos con Cache

```go
// En el Service
func (s *userServiceImpl) GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error) {
    // Intentar cache primero
    cacheKey := fmt.Sprintf("active_users:%d", limit)
    var cached []entities.UserEntity
    if err := s.cache.GetGeneric(ctx, cacheKey, &cached); err == nil {
        return cached, nil
    }
    
    // Usar método custom del repository
    users, err := s.repository.GetActiveUsers(ctx, limit)
    if err != nil {
        return nil, err
    }
    
    // Cachear resultado
    s.cache.SetGeneric(ctx, cacheKey, users, 2*time.Minute)
    
    return users, nil
}
```

### Ejemplo 5: Reportes con Agregaciones

```go
// En el Service
func (s *userServiceImpl) GetUserStatistics(ctx context.Context) (*UserStats, error) {
    // Usar métodos custom de agregación
    total, err := s.repository.Count(ctx)
    if err != nil {
        return nil, err
    }
    
    active, err := s.repository.CountByStatus(ctx, true)
    if err != nil {
        return nil, err
    }
    
    inactive, err := s.repository.CountByStatus(ctx, false)
    if err != nil {
        return nil, err
    }
    
    return &UserStats{
        Total:    total,
        Active:   active,
        Inactive: inactive,
    }, nil
}
```

## 🎯 Cuándo Usar Qué

### Usa CRUD Genérico Para:

✅ **Create** - Crear nuevos registros
```go
user, err := repo.Create(ctx, entity)
```

✅ **Read** - Obtener por ID
```go
user, err := repo.FindByID(ctx, 1)
```

✅ **Update** - Actualizar registro completo
```go
user, err := repo.Update(ctx, entity)
```

✅ **Delete** - Eliminar (soft delete)
```go
err := repo.Delete(ctx, entity)
```

✅ **Search** - Búsqueda con filtros dinámicos
```go
result, err := repo.Search(ctx, filters)
```

### Usa Métodos Custom Para:

✅ **Búsquedas específicas** - Por campos únicos
```go
user, err := repo.GetByEmail(ctx, email)
```

✅ **Queries con lógica de negocio** - Filtros complejos
```go
users, err := repo.GetActiveUsers(ctx, limit)
```

✅ **Agregaciones** - COUNT, SUM, AVG
```go
count, err := repo.CountByStatus(ctx, true)
```

✅ **Updates parciales** - Un campo específico
```go
err := repo.UpdateStatus(ctx, id, false)
```

✅ **Bulk operations** - Operaciones en lote
```go
err := repo.BulkUpdateStatus(ctx, ids, true)
```

## 🔄 Flujo Completo: Crear Nueva Entidad

### 1. Entity (Domain)
```go
// internal/entities/product_entity.go
type ProductEntity struct {
    ID          int
    UUID        uuid.UUID
    Name        string
    Price       float64
    Stock       int
    CreatedAt   time.Time
    UpdatedAt   time.Time
    DeletedAt   gorm.DeletedAt
}
```

### 2. Model (Database)
```go
// internal/models/product.go
type ProductModel struct {
    crud.DefaultModel
    Name  string  `gorm:"not null"`
    Price float64 `gorm:"not null"`
    Stock int     `gorm:"default:0"`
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

### 3. Repository
```go
// internal/repositories/product_repository.go
type ProductRepository interface {
    crud.CRUDRepository[entities.ProductEntity, int, *models.ProductModel]
    
    // Métodos custom
    GetByName(ctx context.Context, name string) (entities.ProductEntity, error)
    GetLowStock(ctx context.Context, threshold int) ([]entities.ProductEntity, error)
}

func NewProductRepository(db *gorm.DB) ProductRepository {
    return &productRepositoryImpl{
        CRUDRepository: crud.NewCRUDRepository[entities.ProductEntity, int, *models.ProductModel](db),
        db:             db,
    }
}

// Implementar solo métodos custom
func (r *productRepositoryImpl) GetByName(ctx context.Context, name string) (entities.ProductEntity, error) {
    var model models.ProductModel
    result := r.db.WithContext(ctx).Where("name = ?", name).First(&model)
    if result.Error != nil {
        return entities.ProductEntity{}, result.Error
    }
    return model.ToDomain(), nil
}
```

### 4. Service
```go
// internal/services/product/product.go
type ProductService interface {
    Create(ctx context.Context, req request.CreateProductRequest) (entities.ProductEntity, error)
    GetByID(ctx context.Context, id int) (entities.ProductEntity, error)
    Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.ProductEntity], error)
}

func (s *productServiceImpl) Create(ctx context.Context, req request.CreateProductRequest) (entities.ProductEntity, error) {
    entity := entities.ProductEntity{
        Name:  req.Name,
        Price: req.Price,
        Stock: req.Stock,
    }
    
    // Usar CRUD genérico
    return s.repository.Create(ctx, entity)
}
```

### 5. Controller
```go
// internal/controllers/rest/product_controller.go
func (c *ProductController) Create(ginCtx *gin.Context) {
    ctx := contextBia.RequestContext(ginCtx)
    
    var req request.CreateProductRequest
    ginCtx.ShouldBindJSON(&req)
    
    product, err := c.service.Create(ctx, req)
    if err != nil {
        // handle error
    }
    
    ginCtx.JSON(201, product)
}
```

### 6. Router
```go
// pkg/router/router.go
products := publicGroup.Group("/products")
{
    products.POST("", cfg.ProductController.Create)
    products.POST("/search", cfg.ProductController.Search)
    products.GET("/:id", cfg.ProductController.GetByID)
}
```

## 📚 Recursos

- [GENERIC_CRUD.md](./GENERIC_CRUD.md) - Documentación completa del sistema genérico
- [CUSTOM_REPOSITORY_PATTERNS.md](./CUSTOM_REPOSITORY_PATTERNS.md) - 12 patrones de métodos custom
- [INTEGRATION_COMMONS.md](./INTEGRATION_COMMONS.md) - Integración con bia-commons-go

---

**¡Ahora tienes todo lo necesario para desarrollar con el template!** 🚀
