# Greta Veterinaria API

Backend REST para la gestión clínica y comercial de Greta Veterinaria. Está construido con Laravel for Go y PostgreSQL, con API versionada en `/api/v1`, autenticación Bearer y respuestas en español.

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
- Ventas con pagos mixtos, descuentos y anulación
- Devoluciones parciales y totales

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

3. Configura la conexión a PostgreSQL en `.env`:

```text
DB_CONNECTION=pgsql
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=greta-dev
DB_USERNAME=postgres
DB_PASSWORD=postgres
```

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

Para que la cuenta `propietario@greta.com` vea datos de propietario, debe estar vinculada a un tercero con `is_owner=true`. Se puede hacer con `PATCH /api/v1/third-parties/{thirdParty}` enviando `user_id`.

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

## Documentación de la API

- Swagger UI: `http://127.0.0.1:8000/api/v1/docs`
- Contrato OpenAPI: `http://127.0.0.1:8000/api/v1/openapi.yaml`
- Archivo versionado: `resources/openapi/openapi.yaml`

El spec incluye todos los endpoints, esquemas, enums, seguridad Bearer y ejemplos de ventas y devoluciones.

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

Los listados son paginados con el parámetro `page`; el tamaño lo define `PAGINATION_PER_PAGE`.

## Ejemplo de venta

```bash
curl -s -X POST http://127.0.0.1:8000/api/v1/sales \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "customer_name": "CLIENTE PRUEBA",
    "customer_document_type": "CC",
    "customer_document_number": "1020304051",
    "items": [
      {"product_id": "uuid-del-producto", "quantity": 2, "discount": 0}
    ],
    "payments": [
      {"method": "efectivo", "amount": 60000, "received": 60000}
    ]
  }'
```

## Ejemplo de devolución

```bash
curl -s -X POST http://127.0.0.1:8000/api/v1/sales/{sale}/returns \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "producto vencido",
    "items": [
      {"sale_item_id": "uuid-de-la-linea", "quantity": 1}
    ]
  }'
```

El consecutivo interno de la devolución es `DEV-0001` y el código de referencia de la nota crédito es `NC-...`. El reembolso siempre es en efectivo.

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
tests/feature/    pruebas HTTP y de comportamiento
```

## Notas

- `docs/` está ignorada por Git; el contrato OpenAPI vive en `resources/openapi/`.
- No se envían facturas ni notas crédito a Factus todavía. Los campos electrónicos quedan preparados.
- No se usan lotes ni fechas de vencimiento en productos.
- Citas, consultas, tratamientos preventivos, ventas y devoluciones no se borran físicamente.
- No vuelvas a correr `go run . db:seed sales` sobre una base que ya tiene ventas, porque se duplicarían los consecutivos.
- Para regenerar el diagrama ER:

```bash
./docs/generate_er.sh
```

## Licencia

Este proyecto usa la licencia MIT incluida en `LICENSE.md`.
