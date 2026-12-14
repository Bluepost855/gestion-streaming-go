# Sistema de Gestión de Streaming

**Evaluación en Contacto con el Docente · Programación Orientada a Objetos · UIDE**

Elías Gabriel Padilla García · 13 de diciembre de 2026

El proyecto gestiona un catálogo de películas, perfiles y avances de reproducción simulada. Esta entrega continúa los dos trabajos autónomos y agrega una API HTTP en Go con ocho operaciones. El servidor recibe solicitudes concurrentes y guarda el estado en un archivo JSON.

## Ejecutar

Requiere Go 1.22 o posterior. Usa una terminal situada en esta carpeta.

```powershell
go run ./cmd/servidor -datos datos/final-demo.json -ejemplos
```

La API escucha en http://127.0.0.1:8080. Usa un archivo nuevo con `-ejemplos`: agrega C01 (La ruta del agua, 90 min), C02, P01 (Ana) y P02 (Luis). Para reabrir la misma sesión ejecuta el comando con la misma ruta, sin `-ejemplos`. Usa un solo proceso por archivo. Importa `Streaming.postman_collection.json` en Postman y ejecuta sus solicitudes en orden. La consola previa sigue disponible con `go run ./cmd/streaming`.

## Ocho servicios web

| Método y ruta | Operación | Ejemplo de cuerpo |
| --- | --- | --- |
| GET /peliculas?q=Documental | Buscar o listar películas. `incluir_retiradas=true` incluye las retiradas | |
| POST /peliculas | Registrar película | `{"id":"C03","titulo":"Horizonte","genero":"Aventura","duracion":80}` |
| PATCH /peliculas/C03/titulo | Cambiar título | `{"titulo":"Horizonte abierto"}` |
| PUT /peliculas/C01/disponibilidad | Habilitar o retirar | `{"disponible":false}` |
| POST /perfiles | Registrar perfil | `{"id":"P03","nombre":"María"}` |
| GET /perfiles/P01/historial | Consultar historial, incluso de películas retiradas | |
| GET /perfiles/P01/avances/C01 | Consultar minuto para iniciar o reanudar | |
| PUT /perfiles/P01/avances/C01 | Guardar minuto de pausa | `{"minuto":35}` |

Usa `Content-Type: application/json` para solicitudes con cuerpo. Las operaciones devuelven 200 o 201 cuando se completan. Devuelven 400 por datos inválidos, 404 por registros inexistentes, 409 por duplicados o títulos retirados y 500 si no se puede guardar. Los perfiles son identificadores de espectadores. La reproducción se simula. El alcance es local, en un solo proceso.

## Diseño y verificación

La capa HTTP convierte el JSON en argumentos de los métodos de `Sistema`. El dominio conserva `Contenido`, `Perfil`, validaciones y el contrato `Repositorio` con sus implementaciones en memoria y JSON. `net/http` atiende conexiones concurrentes. Un mutex protege cada cambio mientras se prepara, valida, guarda y confirma el nuevo estado. El historial utiliza la combinación de perfil y película.

```powershell
go test -v ./...
go test -v ./internal/api -run TestSolicitudesConcurrentes
go vet ./...
go build ./...
```

La prueba de aceptación por la capa HTTP ejecuta los ocho servicios y reabre el archivo de datos. La prueba de concurrencia arranca 12 escrituras con goroutines y un canal de inicio, espera con WaitGroup y verifica los 12 avances tras reabrir JSON.
