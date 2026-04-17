# PlazaCo: plaza de comercio en linea

**PlazaCo** es el nombre del proyecto: una *plaza* digital donde conviven ofertas, compradores y pedidos. La idea es la misma que un gran marketplace (catalogo publico, cuentas de usuario, ordenes), sin copiar marcas ni nombres ajenos.

Este documento unico resume como arranque el repositorio, como organice el codigo en Go y como empaqueto cada microservicio con Docker y PostgreSQL.

## Que incluye

- **API Gateway** (`services/gateway`, puerto 8080): punto unico de entrada HTTP; reenvia trafico a los demas servicios bajo rutas versionadas `/api/v1/...`.
- **Catalogo** (`services/catalog`, 8081): productos en PostgreSQL (base `catalog_db`).
- **Usuarios** (`services/users`, 8082): registro y consulta de usuarios (base `users_db`).
- **Pedidos** (`services/orders`, 8083): creacion de ordenes con validacion del producto llamando al catalogo por HTTP (base `orders_db`).

Cada servicio tiene **su propia base de datos** (patron *database per service*), alineado con microservicios reales.

## Como empece: monorepo y `go.work`

1. Cree la carpeta raiz `C:\PlazaCo`.
2. Defini un **workspace de Go** en `go.work` listando:
   - el paquete compartido `pkg/httpx` (respuestas JSON y errores HTTP reutilizables),
   - y cada microservicio bajo `services/<nombre>`.
3. Cada microservicio es un **modulo Go independiente** (`go.mod` propio), con `replace` local hacia `pkg/httpx` para desarrollo sin publicar modulos remotos.

El workspace permite compilar y trabajar desde la raiz con una sola vista del codigo, manteniendo limites claros entre servicios.

## Estructura tipica de un servicio

Cada servicio sigue una capa similar (SOLID y separacion de responsabilidades):

| Carpeta | Rol |
|--------|-----|
| `cmd/<servicio>/main.go` | Composicion: configuracion, base de datos, migracion, inyeccion de dependencias, servidor HTTP y apagado ordenado. |
| `internal/config` | Lectura de variables de entorno (puerto, URL de Postgres, URLs de otros servicios si aplica). |
| `internal/domain` | Tipos de negocio (producto, usuario, pedido) y DTO de entrada. |
| `internal/repository` | **Patron Repository**: interfaces y implementacion PostgreSQL (`database/sql` + `lib/pq`). |
| `internal/service` | Reglas de negocio y validaciones; depende de interfaces del repositorio (y de clientes HTTP en pedidos). |
| `internal/handler` | Adaptador HTTP: decodifica JSON, llama al servicio, escribe status y cuerpo. |
| `internal/migration` | DDL minimo (`CREATE TABLE IF NOT EXISTS`) para arranque sin herramienta externa de migraciones. |

**Pedidos** ademas usa `internal/catalog` con un **cliente HTTP** que implementa una interfaz pequena (`Client`): asi el dominio de pedidos no acopla detalles de red (principio de inversion de dependencias / adaptador).

## Patrones y principios aplicados

- **Repository**: persistencia detras de interfaces; los servicios no conocen SQL directamente.
- **Service layer**: validacion y orquestacion (por ejemplo, pedidos consultan precio al catalogo antes de guardar).
- **Gateway como proxy**: reenvio HTTP con `StripPrefix` para exponer una API unificada sin duplicar logica de negocio en el borde.
- **Inyeccion de dependencias manual** en `main`: constructores explicitos, sin contenedor magico, facil de leer y probar.
- **Apagado graceful** con `signal.Notify` y `Server.Shutdown` para cortes limpios.

## Como empaqueto cada microservicio (Docker)

- El `docker-compose.yml` en la raiz levanta **PostgreSQL 16** y los cuatro binarios. Desde el **host** (DBeaver, `psql`, etc.) puedes conectar por cualquiera de los puertos publicados **5420**, **5421** o **5422** (todos apuntan al mismo Postgres en el contenedor, puerto interno 5432). Los microservicios dentro de Compose siguen usando `postgres:5432`.
- El script `docker/postgres/init-databases.sh` se monta en `docker-entrypoint-initdb.d` y crea las bases `catalog_db`, `users_db` y `orders_db` la primera vez que arranca el volumen.
- Cada servicio tiene un **Dockerfile multietapa**:
  - etapa `build`: imagen `golang:1.22-alpine`, copia todo el monorepo (`COPY . .`), compila desde `services/<nombre>` con `CGO_ENABLED=0` y flags `-ldflags="-s -w"` para binario pequeno;
  - etapa final: `alpine`, usuario no root, solo el binario.

El **contexto de build** de Compose es la raiz del proyecto (`context: .`), para que el `go.work` y `pkg/httpx` esten disponibles durante la compilacion.

## Variables de entorno relevantes

| Servicio | Variables |
|----------|-----------|
| Catalogo | `CATALOG_ADDR` (por defecto `:8081`), `CATALOG_DATABASE_URL` |
| Usuarios | `USERS_ADDR` (`:8082`), `USERS_DATABASE_URL` |
| Pedidos | `ORDERS_ADDR` (`:8083`), `ORDERS_DATABASE_URL`, `CATALOG_BASE_URL` |
| Gateway | `GATEWAY_ADDR` (`:8080`), `CATALOG_BASE_URL`, `USERS_BASE_URL`, `ORDERS_BASE_URL` |

En Compose, las URLs internas usan los nombres de servicio DNS de Docker (`http://catalog:8081`, etc.). Si corres el gateway en tu maquina sin Compose, por defecto apunta a `127.0.0.1:8081-8083`.

## Rutas utiles (detras del gateway)

Base: `http://localhost:8080`

- **Swagger UI** (documentacion interactiva): abre en el navegador `http://localhost:8080/swagger/` (el YAML OpenAPI esta en `GET /swagger/openapi.yaml`).
- Salud del gateway: `GET /health`
- Catalogo (prefijo `/api/v1/catalog`): `GET /health`, `GET /products`, `POST /products`, `GET /products/{id}`
- Usuarios (`/api/v1/users`): `GET /health`, `POST /users`, `GET /users/{id}`
- Pedidos (`/api/v1/orders`): `GET /health`, `POST /orders`, `GET /orders/{id}`

Ejemplo de cuerpo para crear producto: `seller_id`, `title`, `description`, `price_cents`, `currency` (opcional; por defecto en logica se usa `COP` si viene vacio en catalogo).

## Como levantar todo

Desde `C:\PlazaCo` (con Docker Desktop en marcha):

```text
docker compose up --build
```

Espera a que Postgres este *healthy* y luego prueba el gateway en el puerto 8080.

## Desarrollo local sin Docker (opcional)

Necesitas Go 1.22+, PostgreSQL local con las tres bases creadas y las URLs en variables de entorno. Desde la raiz, con workspace activo:

```text
go work sync
go run ./services/catalog/cmd/catalog
```

(repite para `users`, `orders`, `gateway` en terminales separados).

---

Este archivo es la unica pieza de documentacion en Markdown del arbol; el resto es codigo y configuracion ejecutable.
