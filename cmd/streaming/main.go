package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

type consola struct {
	entrada *bufio.Scanner
	sistema *streaming.Sistema
	perfil  string
}

func (c *consola) leer(pregunta string) (string, error) {
	fmt.Print(pregunta)
	if !c.entrada.Scan() {
		if err := c.entrada.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(c.entrada.Text()), nil
}
func (c *consola) entero(pregunta string) (int, error) {
	texto, err := c.leer(pregunta)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, &streaming.ErrorValidacion{Campo: "entrada", Motivo: "ingresa un número entero"}
	}
	return n, nil
}
func informar(err error) {
	var validacion *streaming.ErrorValidacion
	if errors.As(err, &validacion) {
		fmt.Println("Dato inválido:", err)
		return
	}
	fmt.Println("No se completó la operación:", err)
}

func main() {
	ruta := flag.String("datos", "datos/sistema.json", "archivo local de datos")
	memoria := flag.Bool("memoria", false, "usar almacenamiento en memoria")
	demo := flag.Bool("demo", false, "ejecutar comprobaciones con datos aislados")
	flag.Parse()
	if *demo {
		if err := demostrar(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	var repositorio streaming.Repositorio = streaming.NuevoRepositorioJSON(*ruta)
	if *memoria {
		repositorio = streaming.NuevoRepositorioMemoria()
	}
	sistema, err := streaming.NuevoSistema(repositorio)
	if err != nil {
		fmt.Fprintln(os.Stderr, "No se pudieron cargar los datos:", err)
		os.Exit(1)
	}
	c := consola{bufio.NewScanner(os.Stdin), sistema, ""}
	fmt.Println("SISTEMA DE GESTIÓN DE STREAMING")
	fmt.Println("Reproducción simulada. El minuto se ingresa manualmente.")
	if *memoria {
		fmt.Println("Modo memoria: los cambios duran esta sesión.")
	} else {
		fmt.Println("Archivo de datos:", *ruta)
	}
	for {
		fmt.Printf("\nPerfil seleccionado: %s\n", c.perfil)
		fmt.Println("1 Buscar películas disponibles   2 Registrar película")
		fmt.Println("3 Cambiar disponibilidad         4 Listar perfiles")
		fmt.Println("5 Registrar perfil              6 Seleccionar perfil")
		fmt.Println("7 Iniciar o reanudar             8 Pausar y guardar minuto")
		fmt.Println("9 Consultar historial          10 Cambiar título")
		fmt.Println("11 Ver catálogo completo       12 Cargar ejemplos en sistema vacío")
		fmt.Println("0 Salir")
		opcion, err := c.leer("Opción: ")
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			informar(err)
			return
		}
		if opcion == "0" {
			fmt.Println("Sesión finalizada.")
			return
		}
		err = c.ejecutar(opcion)
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			informar(err)
		}
	}
}
func (c *consola) ejecutar(opcion string) error {
	switch opcion {
	case "1", "11":
		consulta, err := c.leer("Nombre o género (Enter para listar): ")
		if err != nil {
			return err
		}
		resultados := c.sistema.Buscar(consulta, opcion == "11")
		for _, p := range resultados {
			fmt.Printf("%s  %s  %s  %d min  disponible=%t\n", p.ID(), p.Titulo(), p.Genero(), p.Duracion(), p.Disponible())
		}
		fmt.Printf("Películas encontradas: %d\n", len(resultados))
	case "2":
		id, err := c.leer("ID de película: ")
		if err != nil {
			return err
		}
		titulo, err := c.leer("Título: ")
		if err != nil {
			return err
		}
		genero, err := c.leer("Género: ")
		if err != nil {
			return err
		}
		duracion, err := c.entero("Duración en minutos: ")
		if err != nil {
			return err
		}
		if err := c.sistema.RegistrarContenido(id, titulo, genero, duracion); err != nil {
			return err
		}
		fmt.Println("Película registrada y guardada.")
	case "3":
		id, err := c.leer("ID de película: ")
		if err != nil {
			return err
		}
		valor, err := c.leer("Disponible (s/n): ")
		if err != nil {
			return err
		}
		valor = strings.ToLower(valor)
		if valor != "s" && valor != "n" {
			return &streaming.ErrorValidacion{Campo: "disponibilidad", Motivo: "usa s o n"}
		}
		if err := c.sistema.CambiarDisponibilidad(id, valor == "s"); err != nil {
			return err
		}
		fmt.Println("Disponibilidad actualizada y guardada.")
	case "4":
		for _, p := range c.sistema.Perfiles() {
			fmt.Println(p.ID(), p.Nombre())
		}
	case "5":
		id, err := c.leer("ID de perfil: ")
		if err != nil {
			return err
		}
		nombre, err := c.leer("Nombre: ")
		if err != nil {
			return err
		}
		if err := c.sistema.RegistrarPerfil(id, nombre); err != nil {
			return err
		}
		fmt.Println("Perfil registrado y guardado.")
	case "6":
		id, err := c.leer("ID de perfil: ")
		if err != nil {
			return err
		}
		p, err := c.sistema.Perfil(id)
		if err != nil {
			return err
		}
		c.perfil = p.ID()
		fmt.Println("Perfil seleccionado:", p.Nombre())
	case "7", "8", "9":
		if c.perfil == "" {
			return &streaming.ErrorValidacion{Campo: "perfil", Motivo: "selecciona uno con la opción 6"}
		}
		if opcion == "9" {
			return c.historial()
		}
		id, err := c.leer("ID de película: ")
		if err != nil {
			return err
		}
		if opcion == "8" {
			minuto, err := c.entero("Minuto de pausa: ")
			if err != nil {
				return err
			}
			if err := c.sistema.Pausar(c.perfil, id, minuto); err != nil {
				return err
			}
			fmt.Println("Avance guardado.")
			return nil
		}
		r, err := c.sistema.Reanudar(c.perfil, id)
		if err != nil {
			return err
		}
		if r.Minuto == r.Contenido.Duracion() {
			fmt.Println("Película completada:", r.Contenido.Titulo())
			return nil
		}
		fmt.Printf("Reproducción simulada de %s desde minuto %d de %d.\n", r.Contenido.Titulo(), r.Minuto, r.Contenido.Duracion())
	case "10":
		id, err := c.leer("ID de película: ")
		if err != nil {
			return err
		}
		titulo, err := c.leer("Nuevo título: ")
		if err != nil {
			return err
		}
		if err := c.sistema.RenombrarContenido(id, titulo); err != nil {
			return err
		}
		fmt.Println("Título actualizado y guardado.")
	case "12":
		if err := c.sistema.CargarEjemplos(); err != nil {
			return err
		}
		fmt.Println("C01, C02, P01 y P02 registrados y guardados.")
	default:
		return &streaming.ErrorValidacion{Campo: "opción", Motivo: "selecciona un número del menú"}
	}
	return nil
}
func (c *consola) historial() error {
	historial, err := c.sistema.Historial(c.perfil)
	if err != nil {
		return err
	}
	if len(historial) == 0 {
		fmt.Println("Sin avance previo.")
	}
	for _, h := range historial {
		estado := "en progreso"
		if h.Minuto == h.Contenido.Duracion() {
			estado = "completada"
		}
		if !h.Contenido.Disponible() {
			estado += "; título retirado"
		}
		fmt.Printf("%s  %s  %d/%d min  %s\n", h.Contenido.ID(), h.Contenido.Titulo(), h.Minuto, h.Contenido.Duracion(), estado)
	}
	return nil
}
