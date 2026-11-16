# Sistema de Gestión de Streaming

Proyecto de Programación Orientada a Objetos en Go. En el Autónomo 1 se define el alcance y se prepara una primera demostración en consola. El caso consiste en administrar un catálogo de películas y conservar el avance de cada perfil.

## Alcance

| Módulo | Funciones previstas |
| --- | --- |
| Catálogo | Registrar títulos, consultar por nombre o género y cambiar su disponibilidad. |
| Perfiles | Registrar perfiles con identificador propio, listarlos y seleccionar uno. |
| Seguimiento de reproducción | Iniciar y pausar una reproducción simulada, validar y guardar el minuto, consultar el historial y reanudar los títulos disponibles. |

La demostración usa películas y perfiles ficticios. El proyecto gestiona datos de catálogo y de reproducción simulada en consola.

## Ejecutar la demostración

Con Go 1.22 o superior, desde la raíz del proyecto:

```sh
go run ./cmd/streaming
```

El programa busca un documental. Ana guarda el minuto 35 de una película de 90 minutos y el minuto 95 se rechaza. Luis consulta la misma película y no tiene avance. Al retirar el título, desaparece de los resultados y el historial de Ana conserva el minuto guardado.

## Estructura

- `cmd/streaming` inicializa datos ficticios, llama a las funciones y muestra su resultado.
- `internal/streaming` contiene los tipos y las funciones de consulta, disponibilidad y validación.
- `go.mod` identifica el módulo Go.

Se usan `fmt` para la salida por consola y `strings` para normalizar la búsqueda. El prototipo no requiere paquetes externos.

## Continuación del proyecto

El Autónomo 2 completa el menú de consola y las operaciones planificadas. Los títulos y perfiles se podrán indexar por ID con mapas, y las consultas devolverán listas ordenadas. Los campos que necesiten validación se encapsularán con constructores y métodos. Las operaciones devolverán errores que la consola pueda explicar. Una interfaz pequeña para el almacenamiento del avance permitirá probar el flujo con datos en memoria y añadir un respaldo en JSON en esa siguiente etapa.
