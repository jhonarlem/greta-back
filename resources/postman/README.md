# Postman — Greta API

Colección de pruebas de la API de Greta. Usa los mismos paths y parámetros que el contrato OpenAPI de `resources/openapi/openapi.yaml`.

## Importar

1. Abre Postman.
2. Importa `resources/postman/greta.postman_collection.json`.
3. Importa `resources/postman/greta.local.postman_environment.json`.
4. Selecciona el environment `Greta Local`.

## Ejecutar

1. Ejecuta `Auth > Iniciar sesión`.
   El token se guarda automáticamente en la variable `token`.
2. Ejecuta las carpetas en este orden:
   - Municipios
   - Terceros
   - Usuarios
   - Veterinarios
   - Productos
   - Mascotas
   - Citas
   - Consultas
   - Tratamientos
   - Ventas
   - Devoluciones
3. Los requests de creación guardan los IDs en variables para que los siguientes requests los usen.
4. `Crear venta` guarda `sale` y `saleItem`; `Crear devolución` usa esas variables y guarda `saleReturn`.

## Variables

| Variable | Uso |
|---|---|
| `baseUrl` | URL base, por defecto `http://127.0.0.1:8000` |
| `token` | Token Bearer que guarda el login |
| `municipality` | Municipio que guarda `Buscar municipio` |
| `thirdParty` | Tercero creado |
| `user` | Usuario creado |
| `veterinarian` | Veterinario creado |
| `product` | Producto creado |
| `productPrice` | Precio del producto creado |
| `pet` | Mascota creada |
| `appointment` | Cita creada |
| `consultation` | Consulta creada |
| `preventiveTreatment` | Tratamiento creado |
| `sale` | Venta creada |
| `saleItem` | Primera línea de la venta creada |
| `saleReturn` | Devolución creada |

`baseUrl` no incluye `/api/v1`; las rutas lo agregan.

## Notas

- Las creaciones usan valores aleatorios de Postman para documento, correo y SKU, así puedes correr la colección varias veces.
- Si cambias el puerto del servidor, actualiza `baseUrl` en el environment.
- El login usa `admin@greta.com` / `password`; cambia el body si quieres probar otro rol.
- Para probar devoluciones primero ejecuta `Ventas > Crear venta`, porque necesita `sale` y `saleItem`.
