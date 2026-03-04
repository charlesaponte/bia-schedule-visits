# 🔧 Patrones Custom para Repositorios

Esta guía muestra cómo implementar métodos **no genéricos** (custom) en los repositorios, complementando el CRUD genérico de bia-commons.

## 📋 Tabla de Contenidos

- [Cuándo Usar Métodos Custom](#cuándo-usar-métodos-custom)
- [Estructura Base](#estructura-base)
- [Patrones Comunes](#patrones-comunes)
- [Ejemplos Completos](#ejemplos-completos)
- [Mejores Prácticas](#mejores-prácticas)

## 🤔 Cuándo Usar Métodos Custom

### ✅ USA métodos custom cuando necesites:

1. **Queries específicas** - Búsquedas que no se pueden hacer con filtros genéricos
2. **Joins complejos** - Relaciones entre múltiples tablas
3. **Agregaciones** - COUNT, SUM, AVG, GROUP BY, etc.
4. **Updates parciales** - Actualizar campos específicos sin tocar otros
5. **Bulk operations** - Operaciones en lote optimizadas
6. **Queries con lógica de negocio** - Reglas específicas del dominio

### ❌ NO uses métodos custom para:

1. CRUD básico (Create, Read, Update, Delete) → Ya está en el genérico
2. Búsquedas simples con filtros → Usa `Search()`
3. Paginación estándar → Incluida en el genérico

## 🏗️ Estructura Base

### 1. Definir la Interface

```go
type UserRepository interface {
    // Heredar CRUD genérico
    crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]
    
    // Agregar métodos custom
    GetByEmail(ctx context.Context, email string) (entities.UserEntity, error)
    GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error)
}
```

### 2. Implementación

```go
type userRepositoryImpl struct {
    // Embedir el CRUD genérico
    crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepositoryImpl{
        CRUDRepository: crud.NewCRUDRepository[entities.UserEntity, int, *models.UserModel](db),
        db:             db,
    }
}
```

### 3. Template de Método Custom

```go
func (_self *userRepositoryImpl) MethodName(ctx context.Context, params...) (ReturnType, error) {
    // 1. Agregar tracing
    ctx, span := tracing.StartSpan(ctx, "repository.User.MethodName")
    defer span.End()
    
    // 2. Preparar la query
    var models []models.UserModel
    query := _self.db.WithContext(ctx).
        // ... agregar condiciones
        
    // 3. Ejecutar
    result := query.Find(&models)
    if result.Error != nil {
        return nil, result.Error
    }
    
    // 4. Convertir Model → Entity
    entities := make([]entities.UserEntity, len(models))
    for i, model := range models {
        entities[i] = model.ToDomain()
    }
    
    return entities, nil
}
```

## 📚 Patrones Comunes

### 1. 🔍 Query con Filtro Simple

**Caso de uso**: Buscar por un campo específico

```go
// GetByEmail busca un usuario por email
func (_self *userRepositoryImpl) GetByEmail(ctx context.Context, email string) (entities.UserEntity, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.GetByEmail")
    defer span.End()

    var model models.UserModel
    result := _self.db.WithContext(ctx).
        Where("email = ?", email).
        First(&model)

    if result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            return entities.UserEntity{}, errors.ErrUserNotFound
        }
        return entities.UserEntity{}, result.Error
    }

    return model.ToDomain(), nil
}
```

### 2. 🎯 Query con Múltiples Filtros

**Caso de uso**: Búsqueda con varios criterios

```go
// GetActiveUsers obtiene usuarios activos con límite
func (_self *userRepositoryImpl) GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.GetActiveUsers")
    defer span.End()

    var models []models.UserModel
    result := _self.db.WithContext(ctx).
        Where("active = ?", true).
        Where("deleted_at IS NULL").        // Excluir eliminados
        Order("created_at DESC").            // Ordenar por más recientes
        Limit(limit).
        Find(&models)

    if result.Error != nil {
        return nil, result.Error
    }

    entities := make([]entities.UserEntity, len(models))
    for i, model := range models {
        entities[i] = model.ToDomain()
    }

    return entities, nil
}
```

### 3. 🔤 Query con LIKE (Búsqueda Parcial)

**Caso de uso**: Buscar por coincidencia parcial

```go
// FindByEmailDomain busca usuarios por dominio de email
func (_self *userRepositoryImpl) FindByEmailDomain(ctx context.Context, domain string) ([]entities.UserEntity, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.FindByEmailDomain")
    defer span.End()

    var models []models.UserModel
    result := _self.db.WithContext(ctx).
        Where("email LIKE ?", "%@"+domain).
        Find(&models)

    if result.Error != nil {
        return nil, result.Error
    }

    entities := make([]entities.UserEntity, len(models))
    for i, model := range models {
        entities[i] = model.ToDomain()
    }

    return entities, nil
}
```

**Ejemplo de uso:**
```go
// Buscar todos los usuarios con email de gmail
users, err := repo.FindByEmailDomain(ctx, "gmail.com")
```

### 4. 📊 Agregaciones (COUNT, SUM, AVG)

**Caso de uso**: Contar registros con condiciones

```go
// CountByStatus cuenta usuarios por estado
func (_self *userRepositoryImpl) CountByStatus(ctx context.Context, active bool) (int64, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.CountByStatus")
    defer span.End()

    var count int64
    result := _self.db.WithContext(ctx).
        Model(&models.UserModel{}).
        Where("active = ?", active).
        Count(&count)

    if result.Error != nil {
        return 0, result.Error
    }

    return count, nil
}
```

### 5. ✏️ Update Parcial

**Caso de uso**: Actualizar un campo específico sin tocar otros

```go
// UpdateStatus actualiza solo el campo active
func (_self *userRepositoryImpl) UpdateStatus(ctx context.Context, id int, active bool) error {
    ctx, span := tracing.StartSpan(ctx, "repository.User.UpdateStatus")
    defer span.End()

    result := _self.db.WithContext(ctx).
        Model(&models.UserModel{}).
        Where("id = ?", id).
        Update("active", active)

    if result.Error != nil {
        return result.Error
    }

    if result.RowsAffected == 0 {
        return errors.ErrUserNotFound
    }

    return nil
}
```

### 6. 🔄 Bulk Update

**Caso de uso**: Actualizar múltiples registros en una operación

```go
// BulkUpdateStatus actualiza el estado de múltiples usuarios
func (_self *userRepositoryImpl) BulkUpdateStatus(ctx context.Context, ids []int, active bool) error {
    ctx, span := tracing.StartSpan(ctx, "repository.User.BulkUpdateStatus")
    defer span.End()

    if len(ids) == 0 {
        return nil
    }

    result := _self.db.WithContext(ctx).
        Model(&models.UserModel{}).
        Where("id IN ?", ids).
        Update("active", active)

    if result.Error != nil {
        return result.Error
    }

    return nil
}
```

**Ejemplo de uso:**
```go
// Desactivar usuarios en batch
userIDs := []int{1, 2, 3, 5, 8}
err := repo.BulkUpdateStatus(ctx, userIDs, false)
```

### 7. 📅 Query con Fechas

**Caso de uso**: Filtrar por rangos de fechas

```go
// GetUsersCreatedAfter obtiene usuarios creados después de una fecha
func (_self *userRepositoryImpl) GetUsersCreatedAfter(ctx context.Context, date string, limit int) ([]entities.UserEntity, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.GetUsersCreatedAfter")
    defer span.End()

    var models []models.UserModel
    result := _self.db.WithContext(ctx).
        Where("created_at >= ?", date).
        Order("created_at ASC").
        Limit(limit).
        Find(&models)

    if result.Error != nil {
        return nil, result.Error
    }

    entities := make([]entities.UserEntity, len(models))
    for i, model := range models {
        entities[i] = model.ToDomain()
    }

    return entities, nil
}
```

### 8. 🔗 Joins con Relaciones

**Caso de uso**: Obtener datos de tablas relacionadas

```go
// GetUsersWithOrders obtiene usuarios con sus órdenes
func (_self *userRepositoryImpl) GetUsersWithOrders(ctx context.Context, limit int) ([]entities.UserEntity, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.GetUsersWithOrders")
    defer span.End()

    var models []models.UserModel
    result := _self.db.WithContext(ctx).
        Joins("LEFT JOIN orders ON orders.user_id = users.id").
        Where("orders.id IS NOT NULL").  // Solo usuarios con órdenes
        Group("users.id").                // Evitar duplicados
        Limit(limit).
        Find(&models)

    if result.Error != nil {
        return nil, result.Error
    }

    entities := make([]entities.UserEntity, len(models))
    for i, model := range models {
        entities[i] = model.ToDomain()
    }

    return entities, nil
}
```

### 9. 📈 Agregación con GROUP BY

**Caso de uso**: Contar por categorías

```go
// CountUsersByDomain cuenta usuarios agrupados por dominio de email
func (_self *userRepositoryImpl) CountUsersByDomain(ctx context.Context) (map[string]int64, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.CountUsersByDomain")
    defer span.End()

    type Result struct {
        Domain string
        Count  int64
    }

    var results []Result
    err := _self.db.WithContext(ctx).
        Model(&models.UserModel{}).
        Select("SUBSTRING(email FROM '@(.*)$') as domain, COUNT(*) as count").
        Group("domain").
        Scan(&results).Error

    if err != nil {
        return nil, err
    }

    // Convertir a map
    domainCounts := make(map[string]int64)
    for _, result := range results {
        domainCounts[result.Domain] = result.Count
    }

    return domainCounts, nil
}
```

### 10. 🔍 Query Compleja con Subquery

**Caso de uso**: Queries anidadas

```go
// GetMostActiveUsers obtiene usuarios más activos basado en subquery
func (_self *userRepositoryImpl) GetMostActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.GetMostActiveUsers")
    defer span.End()

    var models []models.UserModel
    
    subQuery := _self.db.Model(&models.OrderModel{}).
        Select("user_id, COUNT(*) as order_count").
        Group("user_id").
        Order("order_count DESC").
        Limit(limit)

    result := _self.db.WithContext(ctx).
        Joins("INNER JOIN (?) as active_users ON users.id = active_users.user_id", subQuery).
        Find(&models)

    if result.Error != nil {
        return nil, result.Error
    }

    entities := make([]entities.UserEntity, len(models))
    for i, model := range models {
        entities[i] = model.ToDomain()
    }

    return entities, nil
}
```

### 11. 🎲 Query con Raw SQL

**Caso de uso**: Queries muy complejas o específicas del DB

```go
// GetUserStatistics obtiene estadísticas complejas con raw SQL
func (_self *userRepositoryImpl) GetUserStatistics(ctx context.Context) (*UserStatistics, error) {
    ctx, span := tracing.StartSpan(ctx, "repository.User.GetUserStatistics")
    defer span.End()

    type Result struct {
        TotalUsers   int64
        ActiveUsers  int64
        AverageAge   float64
    }

    var result Result
    err := _self.db.WithContext(ctx).Raw(`
        SELECT 
            COUNT(*) as total_users,
            COUNT(CASE WHEN active = true THEN 1 END) as active_users,
            AVG(EXTRACT(YEAR FROM AGE(NOW(), created_at))) as average_age
        FROM users
        WHERE deleted_at IS NULL
    `).Scan(&result).Error

    if err != nil {
        return nil, err
    }

    return &UserStatistics{
        Total:      result.TotalUsers,
        Active:     result.ActiveUsers,
        AverageAge: result.AverageAge,
    }, nil
}
```

### 12. 🔄 Transacciones Complejas

**Caso de uso**: Operaciones que requieren atomicidad

```go
// CreateUserWithProfile crea usuario y perfil en transacción
func (_self *userRepositoryImpl) CreateUserWithProfile(ctx context.Context, user entities.UserEntity, profile entities.ProfileEntity) error {
    ctx, span := tracing.StartSpan(ctx, "repository.User.CreateUserWithProfile")
    defer span.End()

    // Iniciar transacción
    tx := _self.db.WithContext(ctx).Begin()
    defer func() {
        if r := recover(); r != nil {
            tx.Rollback()
        }
    }()

    // Crear usuario
    userModel := &models.UserModel{}
    userModel.FromDomain(user)
    
    if err := tx.Create(userModel).Error; err != nil {
        tx.Rollback()
        return err
    }

    // Crear perfil asociado
    profileModel := &models.ProfileModel{}
    profileModel.FromDomain(profile)
    profileModel.UserID = userModel.ID

    if err := tx.Create(profileModel).Error; err != nil {
        tx.Rollback()
        return err
    }

    // Commit
    return tx.Commit().Error
}
```

## ✅ Mejores Prácticas

### 1. Siempre Usar Context

```go
// ✅ CORRECTO
func (r *Repo) Method(ctx context.Context) error {
    result := r.db.WithContext(ctx).Find(&models)
}

// ❌ INCORRECTO
func (r *Repo) Method() error {
    result := r.db.Find(&models)  // Sin context
}
```

### 2. Agregar Tracing a Todos los Métodos

```go
func (r *Repo) Method(ctx context.Context) error {
    ctx, span := tracing.StartSpan(ctx, "repository.Entity.Method")
    defer span.End()
    
    // ... implementación
}
```

### 3. Convertir Siempre Model → Entity

```go
// ✅ CORRECTO - Retornar Entity
func (r *Repo) GetByID(ctx context.Context, id int) (entities.UserEntity, error) {
    var model models.UserModel
    // ... query
    return model.ToDomain(), nil  // Convertir
}

// ❌ INCORRECTO - Retornar Model directamente
func (r *Repo) GetByID(ctx context.Context, id int) (*models.UserModel, error) {
    var model models.UserModel
    // ... query
    return &model, nil  // No exponer el modelo
}
```

### 4. Manejar ErrRecordNotFound

```go
if result.Error != nil {
    if result.Error == gorm.ErrRecordNotFound {
        return entities.UserEntity{}, errors.ErrUserNotFound
    }
    return entities.UserEntity{}, result.Error
}
```

### 5. Validar RowsAffected en Updates/Deletes

```go
result := db.Where("id = ?", id).Delete(&model)
if result.Error != nil {
    return result.Error
}

if result.RowsAffected == 0 {
    return errors.ErrUserNotFound
}
```

### 6. Usar Prepared Statements (Evitar SQL Injection)

```go
// ✅ CORRECTO - Usar placeholders
db.Where("email = ?", email).Find(&users)

// ❌ PELIGROSO - Concatenación de strings
db.Where("email = '" + email + "'").Find(&users)  // SQL Injection!
```

### 7. Optimizar con Índices

```sql
-- En las migraciones
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_active ON users(active);
CREATE INDEX idx_users_created_at ON users(created_at);
```

### 8. Limitar Resultados por Defecto

```go
func (r *Repo) GetAll(ctx context.Context) ([]entities.UserEntity, error) {
    const defaultLimit = 100  // Evitar queries sin límite
    
    var models []models.UserModel
    result := r.db.WithContext(ctx).
        Limit(defaultLimit).
        Find(&models)
    
    // ...
}
```

## 🎯 Resumen

| Patrón | Caso de Uso | Complejidad |
|--------|-------------|-------------|
| Filtro Simple | Buscar por 1 campo | ⭐ Fácil |
| Múltiples Filtros | Buscar por N campos | ⭐ Fácil |
| LIKE | Búsqueda parcial | ⭐ Fácil |
| Agregaciones | COUNT, SUM, AVG | ⭐⭐ Media |
| Update Parcial | Actualizar 1 campo | ⭐ Fácil |
| Bulk Update | Actualizar N registros | ⭐⭐ Media |
| Joins | Relacionar tablas | ⭐⭐⭐ Compleja |
| GROUP BY | Agrupar datos | ⭐⭐ Media |
| Subqueries | Queries anidadas | ⭐⭐⭐ Compleja |
| Raw SQL | SQL custom | ⭐⭐⭐ Compleja |
| Transacciones | Operaciones atómicas | ⭐⭐⭐ Compleja |

## 📖 Referencias

- [GORM Documentation](https://gorm.io/docs/)
- [bia-commons-go](https://github.com/biaenergy/bia-commons-go)
- [SQL Injection Prevention](https://owasp.org/www-community/attacks/SQL_Injection)

---

**Recuerda**: Usa el CRUD genérico para operaciones estándar, y métodos custom solo cuando necesites lógica específica del dominio. 🚀
