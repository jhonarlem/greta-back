# Greta API

API del software Greta, un sistema de gestión clínica y comercial para veterinarias. Está construida con Laravel for Go y PostgreSQL, con versión en `/api/v1`, autenticación Bearer y respuestas en español.

## Documentación de la API

Con el servidor corriendo, la documentación interactiva queda disponible en:

- Swagger UI: **<http://127.0.0.1:8000/api/v1/docs>**
- Contrato OpenAPI: **<http://127.0.0.1:8000/api/v1/openapi.yaml>**

El contrato versionado está en `resources/openapi/openapi.yaml` e incluye todos los endpoints, esquemas, enums, seguridad Bearer y ejemplos de ventas y devoluciones.

## Probar con Docker

Si no quieres instalar Go ni PostgreSQL, levanta todo con Docker:

```bash
docker compose up --build
```

Luego abre:

```text
http://localhost:8000/api/v1/docs
```

La primera vez crea las tablas y carga los datos de prueba. La base del contenedor usa autenticación `trust` solo para local; no la uses en producción. Si ya tenías un volumen de una versión anterior con contraseña, usa `docker compose down -v` una vez. En Windows, el `Dockerfile` normaliza el `entrypoint.sh` para que no falle por CRLF. La guía completa para testers está en `TESTER.md`.

## Stack

- Go 1.27
- Laravel for Go `v0.2.0`
- PostgreSQL
- Inertia + React + TypeScript para la página base
- Tailwind CSS

## Módulos

- Autenticación con tokens opacos
- Usuarios con UUID v7, roles y estado activo
- Municipios DANE
- Terceros con multirol: propietario, proveedor y empleado
- Mascotas con carné e historia clínica
- Veterinarios
- Citas con control de solapamiento
- Productos, servicios e inventario
- Consultas clínicas append-only
- Tratamientos preventivos y alertas
- Ventas con pagos mixtos, descuentos y anulación en modo híbrido POS o factura electrónica Factus v2
- Devoluciones parciales y totales con nota crédito electrónica
- Configuración de la clínica con prefijos de consecutivos y facturación electrónica

## Requisitos

- Go 1.27 o superior
- PostgreSQL
- Opcional: Node.js y npm para compilar assets
- Opcional: Graphviz para regenerar el diagrama ER

## Instalación

1. Clona el repositorio y entra a la carpeta:

```bash
git clone https://github.com/jhonarlem/greta-back.git
cd greta-back
```

2. Copia las variables de entorno:

```bash
cp .env.example .env
```

3. Configura la conexión a PostgreSQL en `.env` con una sola variable:

```text
DATABASE_URL=postgres://postgres@127.0.0.1/greta-dev
```

Si tu PostgreSQL usa contraseña, agrégala en la URL con el formato `usuario:contraseña@host`.

4. Descarga las dependencias:

```bash
go mod download
```

5. Ejecuta las migraciones:

```bash
go run . migrate
```

Si tienes el CLI `laravel` instalado, también puedes usar:

```bash
laravel migrate
```

6. Carga los datos de prueba:

```bash
go run . db:seed
```

7. Levanta el servidor:

```bash
go run . serve
```

La API queda en:

```text
http://127.0.0.1:8000/api/v1
```

Si vas a trabajar con la parte visual:

```bash
npm install
npm run dev
```

## Credenciales de prueba

| Correo | Contraseña | Rol |
|---|---|---|
| `admin@greta.com` | `password` | admin |
| `veterinario@greta.com` | `password` | veterinario |
| `propietario@greta.com` | `password` | propietario |
| `propietario.inactivo@greta.com` | `password` | propietario inactivo |

El seeder deja la cuenta `propietario@greta.com` vinculada a `JUAN PEREZ` (CC 1020304050), dueño de LUNA y MICHI. Si ya tienes una base sembrada antes de este cambio, corre `laravel db:seed third_parties` para aplicar el enlace.

## Autenticación

El login devuelve un token opaco:

```bash
curl -s -X POST http://127.0.0.1:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@greta.com","password":"password"}'
```

Respuesta:

```json
{
  "data": {
    "token": "token-opaco",
    "token_type": "Bearer",
    "expires_at": "2026-12-17T10:00:00-05:00",
    "user": {
      "id": "uuid",
      "name": "ADMINISTRADOR",
      "email": "admin@greta.com",
      "role": "admin",
      "active": true
    }
  }
}
```

Usa el token en las demás peticiones:

```bash
TOKEN="token-opaco"

curl -s http://127.0.0.1:8000/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN"
```

## Límites de la API

- El login permite 5 intentos por minuto por IP.
- Las rutas autenticadas permiten 120 solicitudes por minuto por usuario.
- Al exceder el límite responde `429 Too Many Requests` con el mensaje `Demasiadas solicitudes` y el header `Retry-After`.
- Las respuestas incluyen `X-RateLimit-Limit` y `X-RateLimit-Remaining`.

El throttling usa el cache configurado en `CACHE_STORE`. En producción conviene usar `database` o `redis` para que el conteo se comparta entre procesos.

## Endpoints principales

| Método | Ruta | Descripción |
|---|---|---|
| `POST` | `/auth/login` | Iniciar sesión |
| `GET` | `/auth/me` | Usuario autenticado |
| `POST` | `/auth/logout` | Revocar token |
| `GET` | `/version` | Estado de la API |
| `GET` | `/users` | Listar usuarios |
| `GET` | `/municipalities` | Buscar municipios |
| `GET` | `/third-parties` | Listar terceros |
| `GET` | `/pets` | Listar mascotas |
| `GET` | `/pets/{pet}/card` | Carné digital |
| `GET` | `/pets/{pet}/history` | Historia clínica |
| `GET` | `/veterinarians` | Listar veterinarios |
| `GET` | `/appointments` | Listar citas |
| `GET` | `/products` | Listar productos |
| `GET` | `/consultations` | Listar consultas |
| `GET` | `/preventive-treatments` | Listar tratamientos preventivos |
| `GET` | `/preventive-treatments/alerts` | Alertas de próximas dosis |
| `GET` | `/sales` | Listar ventas |
| `POST` | `/sales` | Emitir venta |
| `POST` | `/sales/{sale}/void` | Anular venta |
| `GET` | `/sales/{sale}/returns` | Listar devoluciones |
| `POST` | `/sales/{sale}/returns` | Registrar devolución |
| `GET` | `/sale-returns/{saleReturn}` | Ver devolución |
| `GET` | `/settings` | Configuración de la clínica |
| `PATCH` | `/settings` | Actualizar configuración (solo admin) |

Los listados son paginados con el parámetro `page`; el tamaño lo define `PAGINATION_PER_PAGE`.

## Probar desde Swagger o Postman

### Swagger UI

1. Abre <http://127.0.0.1:8000/api/v1/docs>.
2. Ejecuta `POST /auth/login` con `admin@greta.com` y `password`.
3. Copia el token de la respuesta.
4. Haz clic en `Authorize` y pega el token.
5. Prueba cualquier endpoint con `Try it out`.

### Postman

1. Importa `resources/postman/greta.postman_collection.json`.
2. Importa `resources/postman/greta.local.postman_environment.json` y selecciónalo.
3. Ejecuta `Auth > Login`; el token se guarda automáticamente.
4. Ejecuta las carpetas en orden: usuario, tercero, veterinario, producto, mascota, cita, consulta, venta y devolución. Los IDs se guardan en variables.
5. La colección usa `baseUrl=http://127.0.0.1:8000` y los mismos nombres de rutas y variables que el OpenAPI.

La colección de Postman se versiona con el proyecto en `resources/postman/`.

## Pruebas y calidad

```bash
go test ./... -count=1
go vet ./...
gofmt -l .
```

Las pruebas usan la base de pruebas del framework, no la base local.

## Estructura del proyecto

```text
bootstrap/        configuración, CORS, errores y servicios
routes/           rutas de la API
handlers/         handlers HTTP por recurso
actions/          operaciones de dominio y transacciones
models/           modelos, enums y relaciones
policies/         autorización por recurso
database/         migraciones, seeders y factories
resources/openapi contrato OpenAPI y Swagger UI
resources/postman  colección y environment de Postman
docker/            entrypoint del contenedor
Dockerfile         imagen de la API
compose.yaml       API y PostgreSQL juntos
TESTER.md          guía para levantar y probar con Docker
tests/feature/     pruebas HTTP y de comportamiento
```

## Licencia

Este proyecto usa la licencia MIT incluida en `LICENSE.md`.
