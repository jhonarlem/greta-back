# Guía para testers

Esta guía levanta la API de Greta y PostgreSQL con Docker. No necesitas instalar Go, PostgreSQL ni crear la base de datos.

## Requisitos

- Docker Desktop instalado y corriendo.

## Levantar la API

1. Clona el repositorio y entra a la carpeta:

```bash
git clone https://github.com/jhonarlem/greta-back.git
cd greta-back
```

2. Levanta los contenedores:

```bash
docker compose up --build
```

La primera vez tarda un poco porque compila la API, crea las tablas y carga los datos de prueba.

3. Cuando termine, abre:

```text
http://localhost:8000/api/v1/docs
```

Ahí está Swagger UI.

## Credenciales

| Correo | Contraseña | Rol |
|---|---|---|
| `admin@greta.com` | `password` | admin |
| `veterinario@greta.com` | `password` | veterinario |
| `propietario@greta.com` | `password` | propietario |

El propietario ya está vinculado a JUAN PEREZ y puede ver LUNA y MICHI.

## Probar con Postman

1. Importa `resources/postman/greta.postman_collection.json`.
2. Importa `resources/postman/greta.local.postman_environment.json`.
3. Selecciona el environment `Greta Local`.
4. Ejecuta `Auth > Iniciar sesión`; el token se guarda solo.
5. Ejecuta las carpetas en orden: municipios, terceros, usuarios, veterinarios, productos, mascotas, citas, consultas, tratamientos, ventas y devoluciones.

La guía completa de Postman está en `resources/postman/README.md`.

## Comandos útiles

Ver logs:

```bash
docker compose logs -f api
```

Detener:

```bash
docker compose down
```

Empezar de cero, borrando la base y los datos:

```bash
docker compose down -v
docker compose up --build
```

## Windows

Usa Docker Desktop con contenedores Linux, que es la opción normal.

El Dockerfile normaliza el `entrypoint.sh` y elimina los finales de línea CRLF. Así funciona aunque Git haya descargado el archivo con formato de Windows.

Si el contenedor igual falla con un error de `\r` o `no such file or directory`, vuelve a clonar con:

```powershell
git config --global core.autocrlf false
git clone https://github.com/jhonarlem/greta-back.git
```

## Si el puerto 8000 está ocupado

Levanta con otro puerto:

```bash
API_PORT=8001 docker compose up --build
```

Y abre:

```text
http://localhost:8001/api/v1/docs
```

## Qué incluye

- API en `http://localhost:8000`
- PostgreSQL en un contenedor
- Migraciones y datos de prueba automáticos en el primer arranque
- Swagger en `/api/v1/docs`
- Contrato OpenAPI en `/api/v1/openapi.yaml`
- Postman listo para importar

Los datos quedan guardados en un volumen de Docker. Si quieres volver a empezar, usa `docker compose down -v`.

La base de PostgreSQL dentro de Docker usa autenticación `trust` solo para pruebas locales. No uses esta configuración en producción.

Si ya habías levantado una versión anterior que usaba contraseña, borra el volumen una vez:

```bash
docker compose down -v
docker compose up --build
```
