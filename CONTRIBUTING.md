# 🤝 Guía de Contribución

¡Gracias por tu interés en contribuir a BIA Go Template MVC!

## 📋 Antes de Empezar

1. **Lee la documentación completa**:
   - [README.md](./README.md) - Documentación principal
   - [.cursorrules](./.cursorrules) - Reglas y convenciones
   - [GENERIC_CRUD.md](./GENERIC_CRUD.md) - CRUD genérico
   - [CUSTOM_REPOSITORY_PATTERNS.md](./CUSTOM_REPOSITORY_PATTERNS.md) - Patrones custom

2. **Asegúrate de usar la última versión de `bia-commons-go`**:
   ```bash
   go get -u github.com/biaenergy/bia-commons-go
   go mod tidy
   ```

3. **Configura tu entorno**:
   ```bash
   make install-tools
   make docker-up
   ```

## 🎯 Proceso de Contribución

### 1. Fork y Clone

```bash
# Fork el repositorio en GitHub
# Luego clona tu fork
git clone https://github.com/TU_USUARIO/bia-go-template-mvc.git
cd bia-go-template-mvc
```

### 2. Crea una Rama

```bash
git checkout -b feature/mi-nueva-funcionalidad
# o
git checkout -b fix/correccion-de-bug
```

### 3. Desarrolla tu Cambio

Sigue las reglas definidas en [.cursorrules](./.cursorrules):

- ✅ Usa CRUD genérico de `bia-commons-go` cuando sea posible
- ✅ Separa Entity (dominio) de Model (BD)
- ✅ Embeds `crud.DefaultModel` en modelos
- ✅ Embeds `crud.CRUDRepository` en repositorios
- ✅ Usa `RequestContext` y tracing en todas las capas
- ✅ Escribe tests con 80%+ de cobertura
- ✅ Documenta con Swagger

### 4. Ejecuta Tests

```bash
# Tests unitarios
make test

# Cobertura
make test-coverage

# Linter
make lint
```

### 5. Genera Mocks y Swagger

```bash
# Si modificaste interfaces
make mock

# Si modificaste controllers
make swagger
```

### 6. Commit

Usa [Conventional Commits](https://www.conventionalcommits.org/):

```bash
git add .
git commit -m "feat: agregar búsqueda por rango de fechas"
# o
git commit -m "fix: corregir validación de email"
# o
git commit -m "docs: actualizar README con nuevos ejemplos"
```

**Tipos de commit**:
- `feat`: Nueva funcionalidad
- `fix`: Corrección de bug
- `docs`: Documentación
- `test`: Tests
- `refactor`: Refactorización
- `style`: Formato de código
- `chore`: Tareas de mantenimiento

### 7. Push y Pull Request

```bash
git push origin feature/mi-nueva-funcionalidad
```

Luego crea un Pull Request en GitHub con:
- **Título claro**: "feat: agregar búsqueda por rango de fechas"
- **Descripción detallada**: Qué, por qué y cómo
- **Tests**: Evidencia de que los tests pasan
- **Screenshots**: Si aplica

## ✅ Checklist Pre-Commit

Antes de hacer commit, verifica:

- [ ] ¿Usé la última versión de `bia-commons-go`?
- [ ] ¿Verifiqué si existe algo similar en commons?
- [ ] ¿Model embeds `crud.DefaultModel`?
- [ ] ¿Repository embeds `crud.CRUDRepository`?
- [ ] ¿Separé Entity de Model correctamente?
- [ ] ¿Usé `RequestContext` y tracing?
- [ ] ¿Implementé tests con 80%+ cobertura?
- [ ] ¿Generé mocks actualizados?
- [ ] ¿Agregué comentarios útiles?
- [ ] ¿Actualicé Swagger docs?
- [ ] ¿El código compila sin warnings?
- [ ] ¿Los tests pasan?
- [ ] ¿Ejecuté `make lint`?

## 🧪 Testing

### Cobertura Mínima Requerida

- **Services**: 80%+
- **Repositories**: 80%+
- **Mappers**: 90%+
- **Controllers**: 70%+

### Estructura de Tests

```go
func TestFeature_Success(t *testing.T) {
    // Arrange
    mockRepo := new(MockRepository)
    service := NewService(mockRepo)
    
    // Setup mocks
    mockRepo.On("Method", mock.Anything).Return(expectedResult, nil)
    
    // Act
    result, err := service.Method(context.Background())
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, expectedResult, result)
    mockRepo.AssertExpectations(t)
}
```

## 📝 Documentación

### Comentarios en Código

```go
// ✅ CORRECTO - Comentario útil
// GetActiveUsers retrieves all active users ordered by creation date.
// Returns up to 'limit' users. Uses cache with 5 minute TTL.
func (r *userRepository) GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error) {
    // ...
}
```

### Swagger

```go
// Create creates a new user
// @Summary Create user
// @Description Creates a new user in the system
// @Tags users
// @Accept json
// @Produce json
// @Param user body request.CreateUserRequest true "User data"
// @Success 201 {object} response.UserResponse
// @Failure 400 {object} commonsApiErrors.APIError
// @Router /users [post]
func (c *UserController) Create(ginCtx *gin.Context) {
    // ...
}
```

## 🚫 Qué NO Hacer

- ❌ NO usar GORM directamente en Services
- ❌ NO crear campos manualmente si están en `DefaultModel`
- ❌ NO implementar CRUD manualmente
- ❌ NO olvidar `RequestContext` y tracing
- ❌ NO mezclar Entity y Model
- ❌ NO hacer commits sin tests
- ❌ NO ignorar el linter

## 🎨 Estilo de Código

Seguimos las convenciones estándar de Go:

```bash
# Formatear código
go fmt ./...

# Vet
go vet ./...

# Linter
make lint
```

## 📞 Soporte

¿Tienes dudas? Contacta:

- 📧 Email: dev@biaenergy.com
- 💬 Slack: #go-template-mvc
- 🐛 Issues: [GitHub Issues](https://github.com/biaenergy/bia-go-template-mvc/issues)

## 📜 Código de Conducta

- Sé respetuoso con otros contribuidores
- Acepta críticas constructivas
- Enfócate en lo mejor para el proyecto
- Mantén un ambiente profesional

---

**¡Gracias por contribuir!** 🎉
