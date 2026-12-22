# Speccly API

Backend REST desarrollado en Go para **Speccly**, una plataforma ligera de gestión de proyectos, espacios de trabajo, módulos y tareas con soporte para flujos de trabajo personales y colaborativos con revisión técnica.

---

## Motivación y propósito del proyecto

Speccly nace como un proyecto de uso personal a partir de la necesidad de contar con una herramienta inspirada en Notion para organizar proyectos y tareas de manera simple, directa y considerablemente más ligera. Muchas plataformas de productividad actuales acumulan demasiadas capas de complejidad para flujos cotidianos de desarrollo; al ser programador, opté por diseñar y construir mi propio sistema desde cero para moldear cada flujo exactamente a mi forma de trabajar.

Además de servir como gestor personal, el proyecto tiene un objetivo práctico inmediato: coordinar y llevar el control de un proyecto universitario en equipo estructurado en **3 fases**. Esto motivó la incorporación de un flujo real de ingeniería (diseño técnico, revisión de diseño, desarrollo, revisión de código y trazabilidad por entregable) junto con vistas de calendario, tableros por módulo y control de permisos por rol. Al ser un sistema de desarrollo propio, cualquier nueva regla, vista o integración que surja durante las fases del proyecto puede implementarse y adaptarse con rapidez sin depender de las limitaciones de herramientas externas.

---

## Stack tecnológico

| Capa | Tecnología | Uso principal |
| :--- | :--- | :--- |
| Lenguaje | Go `1.26.10` | Runtime principal del servidor HTTP y concurrencia. |
| Framework HTTP | Gin `v1.12.0` | Enrutamiento, manejo de contexto y cadena de middlewares. |
| Serialización JSON | `goccy/go-json` (vía `-tags=go_json`) | Sustituye `encoding/json` en Gin para reducir CPU y presión sobre el GC. |
| Base de datos | PostgreSQL + GORM `v1.31.2` (`pgx/v5`) | Persistencia relacional, transacciones explícitas y consultas SQL proyectadas. |
| Caché y estado distribuido | Redis (`go-redis/v9`) | Sesiones activas, tokens revocados, invitaciones con TTL, idempotencia y rate limiting. |
| Autenticación y seguridad | PASETO v2 (`o1egl/paseto`), `gotp`, `bcrypt` (`x/crypto`), `gin-helmet` | Tokens simétricos cifrados, 2FA TOTP, hash de contraseñas y cabeceras HTTP de seguridad. |
| Validación | `go-playground/validator/v10` | Validación declarativa de payloads con nombres de campo basados en tags `json`. |
| Correos | SMTP / Brevo + plantillas HTML (`html/template`) | Confirmación de cuenta, recuperación de contraseña e invitaciones a espacios. |
| Almacenamiento y media | Sistema de archivos local + `disintegration/imaging` | Carga, validación, redimensionamiento de avatares y servicio controlado de archivos. |

---

## Arquitectura y estructura del proyecto

El proyecto adopta una arquitectura de **Monolito Modular orientado a funcionalidades (*Vertical Slice Architecture*)**, combinada internamente con una **separación por capas inspirada en Clean Architecture / Arquitectura Hexagonal pragmática**.

### Por qué esta arquitectura
- **Alta cohesión por dominio:** todo lo necesario para entender o modificar un módulo (`auth`, `user`, `space`, `section`, `tasks`, `storage`) vive agrupado en una sola carpeta en lugar de dispersarse en carpetas globales por tipo de archivo.
- **Bajo acoplamiento entre módulos:** cuando un módulo necesita colaborar con otro (por ejemplo, `tasks` consultando permisos de `space` o metadatos de `section`), solo depende de su interfaz `Service` inyectada desde `internal/routes/deps.go`, nunca de su repositorio ni de sus detalles internos.
- **Simplicidad operativa:** se compila y despliega como un único binario en Go, evitando la latencia de red y complejidad de infraestructura de los microservicios, pero conservando fronteras claras que permitirían escalar o extraer módulos si creciera la demanda.

### Flujo de capas y regla de dependencias

```text
HTTP Request -> Middleware Chain -> Handler -> UseCase -> Domain (interfaces y reglas) <- Repository -> PostgreSQL & Redis
```

Cada módulo en `internal/features/<modulo>` encapsula cuatro archivos con responsabilidades estrictas:

- **`handler.go` (Capa de transporte HTTP):** extrae contexto de autenticación, parámetros de ruta/query, ejecuta binding JSON y traduce resultados o errores de aplicación (`errorsx`) a respuestas HTTP. No contiene reglas de negocio.
- **`usecase.go` (Capa de aplicación):** orquesta casos de uso, coordina permisos, caché en Redis, transacciones explícitas y llamadas a otros servicios. Depende de la interfaz `Repository`, no de GORM.
- **`domain.go` (Núcleo del módulo):** define contratos (`Repository` y `Service`), DTOs de proyección, constructores de entidades (`new*`), mapas de actualización controlada (`build*UpdateData`) y reglas puras de negocio (como la máquina de estados y validación de fechas).
- **`repository.go` (Capa de infraestructura/datos):** implementa `Repository` con acceso exclusivo a PostgreSQL (GORM / SQL proyectado), sin lógica de autorización ni validaciones de negocio.

### Estructura de directorios

```text
speccly/
├── config/
│   ├── db/                     # Conexión GORM/PostgreSQL, pool e inicialización
│   ├── email.go                # Configuración SMTP
│   └── redis.go                # Cliente y pool de Redis
├── docs/
│   ├── spaces-api.md           # Especificación de endpoints de Spaces y miembros
│   ├── sections-api.md         # Especificación de endpoints de Sections
│   ├── tasks-api.md            # Especificación de endpoints de Tasks, entregas y calendario
│   └── permissions-and-rules.md# Matriz formal de roles, permisos y reglas de negocio
├── internal/
│   ├── features/
│   │   ├── auth/               # Registro, login, sesiones, refresh, 2FA y contraseñas
│   │   ├── user/               # Perfil de usuario y carga de avatar
│   │   ├── space/              # Espacios, miembros, invitaciones, roles y dashboard
│   │   ├── section/            # Módulos / secciones por espacio
│   │   ├── tasks/              # Tareas, entregas, comentarios y calendario
│   │   └── storage/            # Gestión y servicio de archivos públicos/privados
│   ├── models/                 # Modelos relacionales de base de datos y paginación
│   ├── routes/                 # Registro de rutas HTTP e inyección de dependencias (deps.go)
│   └── shared/
│       ├── errorsx/            # Errores tipados de aplicación mapeados a HTTP
│       ├── helper/             # Binding JSON, respuestas de error y traducción de errores SQL
│       ├── middleware/         # Auth, idempotencia, rate limiting, logger, request guard, recovery
│       ├── templates/          # Plantillas HTML de correos
│       └── utils/              # PASETO, hashing, paginación común, UUID/IDs y cola de correos
├── sql/
│   ├── data.sql                # Script auxiliar de datos
│   └── insert_data.sql         # Catálogos base (roles, estados, tipos de espacio, modos de ejecución)
├── main.go                     # Arranque del servidor, middlewares globales y graceful shutdown
└── LICENSE
```

---

## Patrones de diseño aplicados

1. **Repository Pattern (invertido por módulo)**: cada feature define su propia interfaz `Repository` en `domain.go` y su implementación `PostgresRepository` en `repository.go`. Los casos de uso dependen de abstracciones, no de GORM directamente.
2. **Inyección de dependencias explícita**: todo el cableado de repositorios, casos de uso, Redis y PASETO se centraliza en `internal/routes/deps.go`, evitando dependencias ocultas o globales dispersas entre capas.
3. **Unit of Work / Transacciones explícitas (`WithTransaction`)**: los repositorios exponen un método `WithTransaction(func(txRepo ...) error)` que crea una instancia del repositorio atada a la transacción activa cuando una operación abarca múltiples tablas (creación de tarea + entregas + miembros, registro + envío de correo, creación de miembro + invitación en Redis).
4. **Proyección de lecturas (DTOs ligeros estilo CQRS pragmático)**: en lugar de devolver entidades completas (`SELECT *`), las consultas internas y de listado proyectan únicamente las columnas estrictamente necesarias (`space.Summary`, `section.Summary`, `tasks.Summary`, `tasks.SubmissionStatusSummary`, `auth.UserBasic`, `auth.TwoFactorInfo`, `storage.FileDeleteInfo`).
5. **Chain of Responsibility (Middlewares HTTP)**: trazabilidad (`RequestID`), logging estructurado (`RequestLogger`), recuperación segura (`SafeRecovery`), compresión condicional, cabeceras de seguridad (`gin-helmet`), CORS estricto, rate limiting distribuido, `RequestGuard`, autenticación PASETO e idempotencia.
6. **Constructores de dominio y actualización parcial controlada**: la creación y actualización de entidades se realiza mediante funciones puras en `domain.go` (`new*`, `build*UpdateData`), centralizando normalización, defaults y validación sin acoplar structs HTTP al dominio.
7. **State Machine en dominio**: las transiciones de estado de las entregas (`TaskSubmission`) se validan mediante funciones deterministas dependientes del rol del usuario y del modo de revisión (`requires_review`).

---

## Decisiones de diseño del sistema

### 1. Espacios personales y de equipo sobre el mismo motor (`requires_review`)
En lugar de duplicar tablas o llenar los servicios de condicionales especiales para distinguir un tablero personal de un proyecto en equipo, el comportamiento se controla mediante `task.requires_review`:

- **Espacio personal o tarea auto-asignada**: si el espacio solo tiene 1 participante o el encargado se asigna una tarea exclusivamente a sí mismo, `requires_review` se establece automáticamente en `false`. Esto permite un flujo directo (`PENDING -> IN_PROGRESS -> DONE / CANCELLED`) sin bloqueos innecesarios.
- **Espacio de equipo**: por defecto `requires_review = true`, habilitando el ciclo completo de ingeniería con compuertas de aprobación de diseño y código (`IN_DESIGN -> DESIGN_REVIEW -> READY_FOR_DEV -> IN_PROGRESS -> CODE_REVIEW -> DONE`).

Esta separación también mantiene los espacios de equipo 100% transparentes y evita tareas ocultas dentro de proyectos compartidos.

### 2. Jerarquía clara de permisos (`Encargados` vs `Miembros`)
Un **Encargado** dentro de un Space es el creador del espacio (`space.created_by`) o un miembro activo (`status_id = 2`) con rol `TECH_LEAD (1)` o `DEVELOPER (2)`. El resto de integrantes operan con rol `MEMBER (3)`.

- Solo los **Encargados** pueden crear/editar tareas, gestionar asignados, ver la vista general completa del espacio (`GET /api/v1/tasks/space/:slug`), aprobar transiciones de revisión, reactivar entregas canceladas y escribir comentarios de revisión.
- Los **Miembros** solo consultan y actualizan sus propias entregas dentro de cada sección o en el calendario; cualquier intento de filtrar por otro `assignee_id` es ignorado del lado del servidor.
- Para que el frontend pueda proteger vistas y acciones sin duplicar reglas, se expone `GET /api/v1/spaces/members/:slug/me` devolviendo `is_owner`, `is_manager`, `role_id` y `role_name`.

### 3. Modelo dual de ejecución: `INDIVIDUAL` vs `COLLABORATIVE`
Una misma tarea soporta dos modalidades a través de `task_submissions` y `submission_members`:

- **`INDIVIDUAL` (`execution_mode_id = 1`)**: genera una `TaskSubmission` independiente por cada `auth_id` asignado, permitiendo seguimiento de progreso, contenido técnico y estado por persona.
- **`COLLABORATIVE` (`execution_mode_id = 2`)**: genera una única `TaskSubmission` con `assignee_id = NULL` y vincula a los participantes en `submission_members`, de modo que todo el equipo colabora sobre el mismo entregable y estado.

Los endpoints de gestión posterior (`POST/DELETE /api/v1/tasks/:id/assignees`) reciben arreglos `auth_ids: []uint64` para cubrir tanto altas/bajas individuales como en lote con una sola petición HTTP.

### 4. Preservación de historial mediante cancelación (`CANCELLED`)
Al retirar un usuario de una tarea individual no se realiza un `DELETE` físico del `TaskSubmission` para no destruir especificaciones previas ni comentarios de revisión. En su lugar, la entrega pasa a estado `9 (CANCELLED)`:

- Ningún usuario puede editar el contenido de una entrega cancelada.
- Solo un Encargado puede reactivarla moviéndola de nuevo a `1 (PENDING)` (o volviendo a asignar al usuario).
- Las entregas canceladas solo son visibles para los Encargados o para el dueño de su propia tarea personal (`requires_review = false`).

### 5. Identificadores por contexto (`slug` UUID vs `id`)
Las rutas orientadas a navegación de interfaz de usuario (acceso a espacios, secciones, miembros, vista general de tareas y calendario) utilizan `slug` UUID para evitar exponer identificadores secuenciales en las URLs del navegador, mientras que las operaciones puntuales sobre recursos ya cargados (`PUT /tasks/:id`, `PUT /submissions/:submission_id/status`) utilizan su clave primaria numérica.

### 6. Invitaciones con ciclo de vida controlado en Redis
Las invitaciones a un Space generan un token aleatorio de alta entropía almacenado en Redis con TTL de **24 horas** junto con una clave de índice activo por `(space_id, auth_id)`. Si el dueño reenvía la invitación, el token anterior se invalida atómicamente antes de emitir el nuevo, y el envío del correo se delega de forma asíncrona para no bloquear la transacción.

---

## Decisiones técnicas y optimizaciones de código

### Rendimiento de base de datos y SQL
- **`SkipDefaultTransaction: true` y `PrepareStmt: true` en GORM**: elimina el sobrecosto de envolver cada escritura simple en `BEGIN ... COMMIT` (reduciendo de 3 viajes a 1 por operación) y reutiliza sentencias preparadas. Las operaciones compuestas mantienen consistencia mediante `WithTransaction`.
- **Pool de conexiones acotado**: configuración explícita de `MaxOpenConns(10)`, `MaxIdleConns(5)`, `ConnMaxLifetime(1h)` y `ConnMaxIdleTime(30m)`.
- **Eliminación de over-fetching**: todos los métodos de validación y lookup seleccionan únicamente los campos requeridos (por ejemplo, `id` y `status_id` en `task_submissions` para evitar leer columnas `content TEXT` pesadas desde PostgreSQL cuando solo se verifica el estado).
- **Agregación directamente en PostgreSQL**: consultas como el calendario de tareas y el detalle de entregas utilizan `COALESCE(jsonb_agg(jsonb_build_object(...)), '[]'::jsonb)` y `ARRAY_AGG` directamente en SQL, evitando consultas N+1 y bucles intermedios de reconstrucción en Go.

### Rendimiento HTTP y uso de memoria
- **JSON acelerado (`-tags=go_json`)**: el binario de producción sustituye el codificador estándar por `goccy/go-json` sin modificar el código de los handlers.
- **Validación de profundidad JSON sin asignaciones**: `RequestGuard` valida tamaño de body (`1 MB` en JSON), `Content-Type` permitido y profundidad máxima de anidación (`20` niveles) mediante un escaneo lineal sobre `[]byte` (saltando cadenas entrecomilladas) en lugar de instanciar un `json.NewDecoder` por petición.
- **Gzip condicional por entorno**: en producción (`GO_ENV=prod`), la compresión Gzip en Gin se desactiva por defecto para delegarla a Nginx (en C), reduciendo CPU/memoria en las goroutines de Go y eliminando conflictos al capturar respuestas en el middleware de idempotencia. Puede controlarse manualmente con `ENABLE_GIN_GZIP`.
- **Logging selectivo con `log/slog`**: en desarrollo imprime solicitudes en formato legible; en producción emite logs estructurados únicamente para respuestas con error (`status >= 400`) o peticiones lentas (`> 200 ms`) incluyendo `request_id`, reduciendo drásticamente el I/O en `stdout`.

### Concurrencia, resiliencia y seguridad
- **Idempotencia atómica en Redis**: el middleware `IdempotencyMiddleware` adquiere el lock con `SET NX` (evitando condiciones de carrera ante doble clic o reintentos simultáneos), construye la clave con scope `idemp:<method>:<path>:<userID>:<key>` (evitando colisiones entre endpoints o usuarios) y aplica timeouts cortos de `300 ms` con degradación controlada si Redis no está disponible.
- **Rate limiting distribuido en Redis**: límite global de `25 req/s` (burst `80`) compartido entre instancias, más un límite estricto independiente de `5 req/min` por IP en endpoints sensibles de autenticación (`/login`, `/register`, `/forgot-password`, `/forward-email-verification`).
- **Autenticación con estado verificable**: tokens PASETO v2 respaldados por sesiones en Redis por plataforma (`web`/`mobile`), soporte de 2FA TOTP, lista negra de tokens en logout y mitigación contra enumeración de cuentas mediante `BurnPasswordCheck`.
- **Parámetros de consulta centralizados**: `utils.ParseStateQuery` unifica el parseo de paginación y filtros (`page`, `page_size`, `limit`, `state`, `status_id`, `section_id`, `assignee_id`, `q`) evitando lógica duplicada en handlers.
- **Apagado controlado (Graceful Shutdown)**: captura de señales `SIGINT`/`SIGTERM` con drenado de conexiones HTTP (timeout de `30s`) y cierre ordenado de Redis y PostgreSQL.

---

## Módulos de la API y documentación

Todas las rutas de negocio están versionadas bajo el prefijo `/api/v1`. Además existe el endpoint de liveness `GET /health`.

| Módulo | Prefijo | Responsabilidad | Documentación detallada |
| :--- | :--- | :--- | :--- |
| Auth | `/api/v1/auth` | Registro, confirmación de cuenta, login, refresh token, logout, recuperación y cambio de contraseña. | `internal/routes/auth.go` |
| Users | `/api/v1/users` | Consulta de perfil (`/me`), completar perfil, actualización y carga de avatar. | `internal/routes/user.go` |
| Spaces | `/api/v1/spaces` | CRUD de espacios, dashboard del espacio, gestión de miembros, invitaciones y consulta de rol efectivo. | [docs/spaces-api.md](docs/spaces-api.md) |
| Sections | `/api/v1/sections` | Módulos o fases dentro de un espacio, listados paginados y cambio de estado. | [docs/sections-api.md](docs/sections-api.md) |
| Tasks | `/api/v1/tasks` | Tareas individuales y colaborativas, entregas, máquina de estados, comentarios y vista calendario. | [docs/tasks-api.md](docs/tasks-api.md) |
| Storage | `/api/v1/storage` | Descarga pública/protegida y eliminación segura de archivos por `slug`. | `internal/routes/storage.go` |

Las reglas de autorización y permisos entre `Space`, `Section` y `Tasks` están formalizadas en [docs/permissions-and-rules.md](docs/permissions-and-rules.md).

---

## Configuración y ejecución

### Requisitos previos
- Go `1.26` o superior
- PostgreSQL `14+`
- Redis `6+`

### Variables de entorno

Crear un archivo `.env` en la raíz del proyecto con la configuración correspondiente:

```env
# Entorno y servidor
GO_ENV=dev
HOST_PORT=8080
ENABLE_GIN_GZIP=true

# Orígenes permitidos (CORS) y enlaces de correo
HOST_URL_DEV=http://localhost:3000
HOST_URL_DEV_V2=http://localhost:5173
HOST_URL_PROD=https://tu-frontend.com
HOST_API_DEV=http://localhost:8080
HOST_API_PROD=https://api.tu-dominio.com
PUBLIC_API_BASE=https://api.tu-dominio.com
COOKIE_DOMAIN=

# Base de datos PostgreSQL
HOST=localhost
PORT=5432
DBUSER=postgres
PASSWORD=tu_password
DBNAME=speccly

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Seguridad (clave de 32 bytes para PASETO v2)
SECRET_KEY_JWT=clave_secreta_de_exactamente_32b

# Correo SMTP
SMTP_HOST=smtp-relay.brevo.com
SMTP_PORT=587
SMTP_USER=usuario_smtp
API_KEY_SMTP=clave_smtp
API_KEY_SMTP_KEY=clave_api_smtp
```

### Inicialización de catálogos

Al iniciar en entorno de desarrollo (`GO_ENV != prod`), GORM ejecuta las migraciones base. Para poblar los catálogos obligatorios (`roles`, `space_types`, `space_member_statuses`, `section_statuses`, `execution_modes`, `submission_statuses`), ejecutar el script SQL incluido:

```bash
psql -h localhost -U postgres -d speccly -f sql/insert_data.sql
```

### Ejecución en desarrollo

```bash
go run -tags=go_json .
```

### Pruebas y verificación estática

```bash
go vet -tags=go_json ./...
go test -race ./...
```

### Compilación para producción

```bash
go build -tags=go_json -ldflags="-s -w" -o bin/speccly .
```

En producción (`GO_ENV=prod`), el servidor enlaza en `127.0.0.1:<HOST_PORT>`, confía únicamente en proxies locales (`127.0.0.1`, `::1`) y desactiva el Gzip de Gin para operar detrás de Nginx.

---

## Licencia

Este proyecto se distribuye bajo la **Non-Commercial License** — consultar el archivo [LICENSE](LICENSE) para más detalles.

Copyright (c) 2026 Moisessantos45.
