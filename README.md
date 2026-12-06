# Sistema de Gestión de Streaming

Aprendizaje Autónomo 2, Programación Orientada a Objetos. Continuación del sistema presentado por Elías Gabriel Padilla García en el Autónomo 1.

## Estado de la verificación

El 6 de diciembre de 2026, el proyecto pasó la [verificación en GitHub Actions](https://github.com/Bluepost855/gestion-streaming-go/actions/runs/47717846250) con Go 1.25.x en Linux y Windows. Pasaron las seis pruebas, `go vet`, la demostración con memoria y JSON y la compilación. Las pruebas del paquete `internal/streaming` alcanzaron una cobertura del 79,4 %. La consola se ejecutó mediante la demostración; no tiene pruebas unitarias propias.

La carpeta local incluye el código formateado y `SistemaStreaming.exe`, descargados de esa ejecución y contrastados con sus huellas SHA-256. En esta PC, Control de aplicaciones de Windows bloquea tanto las herramientas de Go como el ejecutable. Por eso la ejecución local y la grabación de la consola siguen pendientes de un entorno autorizado. El registro original del bloqueo de Go se conserva localmente en `resultado_verificacion.txt`, excluido del repositorio.

Cada actualización del proyecto vuelve a ejecutar el flujo [Verificar proyecto Go](https://github.com/Bluepost855/gestion-streaming-go/actions/workflows/verificar.yml). En sus resultados se pueden consultar los registros y descargar los programas compilados durante 14 días. El flujo solo tiene permisos de lectura sobre el código.

## Abrir y comprobar

Se requiere Go 1.22 o superior. El proyecto utiliza únicamente la biblioteca estándar.

1. Abre `Verificar.cmd` para formatear el código, ejecutar las pruebas, analizarlo, ejecutar una demostración aislada y generar `SistemaStreaming.exe`.
2. Abre `Iniciar.cmd`. Al iniciar por primera vez, usa la opción 12 para cargar los dos títulos y los perfiles Ana y Luis.
3. El programa guarda cada cambio aceptado en `datos/sistema.json`. Salir y abrirlo nuevamente conserva catálogo, perfiles y avances.

Desde una terminal situada en esta carpeta también puedes usar estos comandos.

```sh
go fmt ./...
go test ./...
go vet ./...
go run ./cmd/streaming -demo
go run ./cmd/streaming
```

`-demo` usa una carpeta temporal y dos repositorios independientes. Evita modificar los datos de trabajo. `go run ./cmd/streaming -memoria` permite utilizar la misma consola con el repositorio en memoria durante una sesión.

## Continuidad del Autónomo 1

| Plan presentado | Desarrollo de esta etapa |
| --- | --- |
| Catálogo con búsqueda por nombre y género | Registro validado, búsqueda sin distinguir mayúsculas y listado por ID. |
| Retirar títulos sin perder el historial | Cambio de disponibilidad y bloqueo de nuevas reproducciones de títulos retirados. |
| Perfiles independientes | Registro, selección y mapas por ID. El par perfil-contenido identifica el avance. |
| Pausa y reanudación | Validación de minutos, historial, inicio desde el avance y estado de película completada. |
| Menú de consola | Opciones numeradas con lectura de líneas y conversión segura de enteros. |
| Estructuras y métodos | Objetos con campos internos y operaciones de dominio. |
| Interfaz de persistencia y JSON | Un contrato `Repositorio` guarda el estado completo para recuperar también títulos y perfiles nuevos. |

La interfaz prevista para avances se amplió al estado completo porque recuperar un avance requiere que sigan existiendo su perfil y su película. Se conserva el caso de La ruta del agua, de 90 minutos, y los perfiles P01 y P02.

## Estructuras y responsabilidades

| Tipo | Ubicación | Responsabilidad y uso |
| --- | --- | --- |
| `Contenido` | `internal/streaming/modelos.go` | Agrupa ID, título, género, duración y disponibilidad. `NuevoContenido` valida. `SetTitulo` rechaza texto vacío. Los getters ofrecen lectura. |
| `Perfil` | `modelos.go` | Identifica al espectador. `NuevoPerfil` exige ID y nombre. |
| `Sistema` | `sistema.go` | Coordina registros, búsqueda, disponibilidad y seguimiento. Mantiene los mapas sin exportar. |
| `Repositorio` | `repositorio.go` | Define `Cargar() (Datos, error)` y `Guardar(Datos) error`. El constructor de `Sistema` recibe este contrato. |
| `RepositorioMemoria` | `repositorio.go` | Conserva copias del estado durante la vida de esa instancia. Se usa en pruebas y en la demostración. |
| `RepositorioJSON` | `repositorio.go` | Guarda el estado en un archivo local y lo recupera al iniciar. |
| `Datos`, `FichaContenido`, `FichaPerfil`, `Avance` | `modelos.go` | Representaciones exportadas para serializar. Al cargar se validan y se reconstruyen los objetos. |
| `ErrorValidacion` | `modelos.go` | Informa el campo y el motivo. Implementa `Error() string` y se reconoce con `errors.As`. |
| `consola` | `cmd/streaming/main.go` | Lee entradas, selecciona el perfil y presenta resultados. Cada error permite volver al menú. |

En Go, estos tipos con métodos representan los objetos del problema. La composición y las interfaces permiten organizar el comportamiento. La visibilidad de los campos sin exportar corresponde al paquete, no a una privacidad individual por objeto.

## Decisiones y límites

Los mapas permiten consultar por ID. Las búsquedas recorren los contenidos y devuelven un slice ordenado. En cada cambio se reconstruye una copia del estado, se valida, se guarda y finalmente se confirma. Esta decisión prioriza la consistencia y la facilidad de explicación en un catálogo pequeño. Su costo crece con el tamaño del estado, por lo que un sistema con muchos usuarios necesitaría transacciones y consultas de una base de datos.

La consola recibe copias de los contenidos. Cambiar una copia no modifica los mapas internos. Una operación sobre el sistema pasa por sus métodos y por el repositorio. Los setters con receptor puntero actualizan la instancia sobre la que trabajan y validan antes de asignar.

Un minuto inválido devuelve `ErrorValidacion`. Los errores `ErrDuplicado`, `ErrNoExiste` y `ErrRetirado` se pueden reconocer mediante `errors.Is`. Un error de escritura se devuelve a la consola y evita confirmar el nuevo estado. El archivo temporal se escribe y cierra antes de sustituir el archivo de datos. Un JSON dañado o con versión incompatible detiene la carga y conserva el archivo para revisión.

El sistema representa una reproducción simulada. El usuario indica el minuto manualmente. El alcance es local y para una instancia de la aplicación a la vez. Los papeles de operador y espectador se representan con opciones del menú. La autenticación, el envío de video por red, los pagos y los permisos por rol corresponden a una etapa posterior.

## Recorrido para el video de funcionalidades

Usa una carpeta de datos de demostración nueva para poder repetirlo sin borrar datos.

```sh
go run ./cmd/streaming -datos datos/video2.json
```

Si ya ejecutaste la demostración con ese nombre, usa `datos/video2-toma2.json` para la siguiente toma.

| Acción | Opción y entradas | Resultado esperado |
| --- | --- | --- |
| Cargar ejemplos | 12 | C01, C02, P01 y P02 registrados. |
| Buscar | 1, documental | C01, La ruta del agua, 90 minutos. |
| Seleccionar Ana | 6, P01 | Perfil Ana seleccionado. |
| Iniciar | 7, C01 | Inicia desde minuto 0. |
| Pausar | 8, C01, 35 | Avance guardado. |
| Intentar minuto inválido | 8, C01, 95 | Error de validación. |
| Consultar historial | 9 | C01 conserva 35/90. |
| Seleccionar Luis | 6, P02; después 7, C01 | Inicia desde 0. |
| Intentar ID duplicado | 5, P01, Otra Ana | Identificador duplicado. |
| Retirar película | 3, C01, n | Disponibilidad guardada. |
| Volver a buscar | 1, documental | Cero películas. |
| Consultar Ana | 6, P01; después 9 | 35/90 y título retirado. |
| Intentar reanudar | 7, C01 | Película retirada. |
| Cerrar | 0 | Sesión finalizada. |
| Abrir con la misma ruta | Mismo comando, 6, P01, 9 | Recupera 35/90 y estado retirado. |
| Completar película | 3, C01, s; 8, C01, 90; 9 | Historial muestra completada. |
| Registrar nuevos datos | 2, C03, Horizonte, Aventura, 80; 5, P03, María | Nuevos registros guardados. |

Los resultados de esta tabla describen el comportamiento que debe comprobarse antes de grabar. La ejecución de `Verificar.cmd` permite contrastarlos con el programa.

## Relación con la rúbrica

| Criterio | Evidencia disponible |
| --- | --- |
| Evidencia del paso 1 | Comparación con el plan, responsabilidades documentadas y fuentes del módulo. |
| Posición del estudiante | Justificación de los mapas, las copias de estado y la persistencia del estado completo. |
| Conclusiones y logros | Recorrido de Ana y Luis, resultados esperados y límites explícitos del prototipo. |
| Encapsulación | Campos sin exportar, constructores, getters y setters. |
| Errores e interfaces | Contrato `Repositorio`, dos implementaciones y errores comprobables. |
| Comentarios | Explicaciones de reconstrucción desde JSON, copia previa al cambio y escritura temporal. |

## Fuentes consultadas

- Trabajo entregado del Autónomo 1, páginas 2 a 4, y comentario del docente sobre la demostración de POO.
- [Paso 1, continuación del plan](https://uide.instructure.com/courses/39674/pages/paso-1-contiuacion-del-plan).
- [Paso 2, desarrollo del sistema](https://uide.instructure.com/courses/39674/pages/paso-2-desarrollo-del-sistema).
- [Encapsulación](https://uide.instructure.com/courses/39674/pages/tema-1-encapsulacion).
- [Métodos setter](https://uide.instructure.com/courses/39674/pages/1-dot-1-metodos-setter).
- [Manejo de errores](https://uide.instructure.com/courses/39674/pages/1-dot-3-manejo-de-errores).
- [Creación de interfaces](https://uide.instructure.com/courses/39674/pages/2-dot-1-creacion).
- [Implementación de interfaces](https://uide.instructure.com/courses/39674/pages/2-dot-2-implementacion).
- [Polimorfismo mediante interfaces](https://uide.instructure.com/courses/39674/pages/2-dot-3-polimorfismo-mediante-interfaces).

## Entrega

La consigna solicita dos videos y el código en el repositorio del grupo. El Autónomo 2 continúa el mismo repositorio utilizado en el primer trabajo: `https://github.com/Bluepost855/gestion-streaming-go`. El historial conserva el prototipo anterior. El desarrollo incorpora objetos encapsulados, manejo de errores, interfaces, menú de consola, persistencia JSON y pruebas automáticas. Los guiones y las diapositivas para grabar se encuentran en la carpeta local TA2. Los videos se graban en un entorno donde pueda ejecutarse el programa y se añaden a la entrega de Canvas junto con el enlace al repositorio.
