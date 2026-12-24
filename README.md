# inventario-api

API de inventario en Go, organizada por responsabilidades:

- `cmd/api`: punto de entrada y ensamblado de dependencias.
- `internal/domain`: entidades y reglas centrales, sin dependencias de infraestructura.
- `internal/service`: casos de uso y contratos que estos necesitan.
- `internal/repository/mysql`: adaptadores de persistencia MySQL.
- `internal/handler/http`: transporte HTTP y conversión de solicitudes/respuestas.
- `migrations`: cambios versionados del esquema de base de datos.
- `docs`: decisiones y documentación técnica.

Las dependencias deben apuntar hacia el dominio: los handlers llaman a servicios, y los adaptadores implementan los contratos requeridos por los servicios. El dominio no importa HTTP ni MySQL.

## Desarrollo

Copia `.env.example` a `.env` y completa la configuración local cuando se conecte la base de datos. No subas `.env` al repositorio.

```sh
go test ./...
```
