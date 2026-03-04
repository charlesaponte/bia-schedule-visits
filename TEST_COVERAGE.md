# 📊 Test Coverage Report

## Resumen General

Este template incluye tests unitarios completos con mocks generados automáticamente usando Mockery.

## Cobertura por Módulo

| Módulo | Cobertura | Estado |
|--------|-----------|--------|
| **Mappers** | **100.0%** | ✅ Completo |
| **Services** | **86.8%** | ✅ Excelente |
| **Repositories** | **80.0%** | ✅ Bueno |
| **Controllers** | En progreso | ⚠️ Parcial |

## Mocks Generados

Los mocks se generan automáticamente con Mockery y se encuentran en `./mocks/`:

- `mock_UserRepository.go` - Mock del repositorio de usuarios
- `mock_UserService.go` - Mock del servicio de usuarios

## Ejecutar Tests

### Todos los tests
```bash
make test
```

### Tests con cobertura
```bash
make test-coverage
```

### Tests de un módulo específico
```bash
go test ./internal/services/user -v -cover
go test ./internal/repositories -v -cover
go test ./internal/mappers -v -cover
```

### Generar mocks
```bash
make mock
```

## Estructura de Tests

### Services (`internal/services/user/user_test.go`)
- ✅ Create (success, email exists, repository error)
- ✅ Update (success, not found, repository error)
- ✅ Delete (success, not found, repository error)
- ✅ GetByID (success, not found)
- ✅ GetAll (success, repository error)
- ✅ Search (success)
- ✅ GetByEmail (success)
- ✅ PublishUserEvent (nil producer, with producer)

**Cobertura: 86.8%**

### Repositories (`internal/repositories/user_repository_test.go`)
- ✅ GetByEmail (success, not found, database error)
- ✅ GetActiveUsers (success)
- ✅ FindByEmailDomain (success)
- ✅ CountByStatus (success)
- ✅ UpdateStatus (success)
- ✅ BulkUpdateStatus (success, empty IDs)
- ✅ GetUsersCreatedAfter (success)
- ✅ UserModel (TableName, FromDomain, ToDomain)

**Cobertura: 80.0%**

### Mappers (`internal/mappers/user_mapper_test.go`)
- ✅ RequestToEntity
- ✅ EntityToResponse
- ✅ UpdateRequestToEntity (normal, empty name, nil active)
- ✅ MapAPIError (user not found, email exists, unknown error)

**Cobertura: 100.0%**

### Controllers (`internal/controllers/rest/user_controller_test.go`)
- ✅ Create (success, invalid JSON, service error)
- ✅ GetByID (success, invalid ID, not found)
- ✅ GetAll (success, invalid limit, service error)
- ✅ Update (success, invalid ID, invalid JSON)
- ✅ Delete (success, invalid ID, not found)
- ⚠️ Search (en progreso)

## Tecnologías de Testing

- **Testing Framework**: Go testing standard library
- **Assertions**: `github.com/stretchr/testify/assert`
- **Mocking**: `github.com/stretchr/testify/mock`
- **Mock Generation**: `github.com/vektra/mockery/v2`
- **SQL Mocking**: `github.com/DATA-DOG/go-sqlmock`
- **HTTP Testing**: `net/http/httptest`

## Mejores Prácticas Implementadas

1. **Mocks Automáticos**: Generados con Mockery para interfaces
2. **Table-Driven Tests**: Para casos múltiples
3. **Arrange-Act-Assert**: Patrón AAA en todos los tests
4. **Isolation**: Cada test es independiente
5. **Coverage**: Objetivo de 80%+ en módulos core
6. **Fast Tests**: Sin dependencias externas (DB, Redis, Kafka)

## Próximos Pasos

- [ ] Completar tests de controllers (Search endpoint)
- [ ] Agregar tests de integración
- [ ] Configurar CI/CD con coverage reports
- [ ] Agregar benchmarks para operaciones críticas

## Comandos Útiles

```bash
# Ver cobertura en HTML
make test-coverage
open coverage.html

# Ejecutar solo tests rápidos
go test -short ./...

# Ejecutar tests con race detector
go test -race ./...

# Ejecutar tests en modo verbose
go test -v ./...
```
