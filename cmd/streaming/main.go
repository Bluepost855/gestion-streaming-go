package main

import (
	"fmt"

	"github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

func main() {
	catalogo := []streaming.Contenido{
		{ID: "C01", Titulo: "La ruta del agua", Genero: "Documental", Duracion: 90, Disponible: true},
		{ID: "C02", Titulo: "Cielo de páramo", Genero: "Drama", Duracion: 76, Disponible: true},
	}
	perfiles := []streaming.Perfil{
		{ID: "P01", Nombre: "Ana"},
		{ID: "P02", Nombre: "Luis"},
	}
	avances := make(map[streaming.ClaveAvance]int)

	fmt.Println("Sistema de gestión de streaming")
	fmt.Println("Demostración con datos ficticios")
	fmt.Println()
	fmt.Println("Búsqueda por género: documental")
	for _, titulo := range streaming.BuscarDisponibles(catalogo, "documental") {
		fmt.Printf("%s  %s  (%d min)\n", titulo.ID, titulo.Titulo, titulo.Duracion)
	}

	perfil, existePerfil := streaming.BuscarPerfil(perfiles, "P01")
	titulo, existeTitulo := streaming.BuscarContenido(catalogo, "C01")
	if !existePerfil || !existeTitulo || !titulo.Disponible {
		fmt.Println("No se puede iniciar la reproducción simulada.")
		return
	}

	clave := streaming.ClaveAvance{PerfilID: perfil.ID, ContenidoID: titulo.ID}
	if minuto, valido := streaming.CalcularAvance(titulo, 35); valido {
		avances[clave] = minuto
		fmt.Printf("%s guardó el minuto %d de %d.\n", perfil.Nombre, minuto, titulo.Duracion)
	}
	if _, valido := streaming.CalcularAvance(titulo, 95); !valido {
		fmt.Println("Minuto 95 rechazado. Se conserva el minuto 35.")
	}

	mostrarAvance(perfiles[0], titulo, avances)
	mostrarAvance(perfiles[1], titulo, avances)

	catalogo, _ = streaming.CambiarDisponibilidad(catalogo, titulo.ID, false)
	titulo, _ = streaming.BuscarContenido(catalogo, titulo.ID)
	fmt.Printf("Tras retirar %s, la búsqueda devuelve %d títulos.\n",
		titulo.ID, len(streaming.BuscarDisponibles(catalogo, "documental")))
	mostrarAvance(perfil, titulo, avances)
}

func mostrarAvance(perfil streaming.Perfil, titulo streaming.Contenido, avances map[streaming.ClaveAvance]int) {
	clave := streaming.ClaveAvance{PerfilID: perfil.ID, ContenidoID: titulo.ID}
	minuto, existe := avances[clave]
	if !existe {
		fmt.Printf("%s no tiene avance previo en %s.\n", perfil.Nombre, titulo.Titulo)
		return
	}
	if !titulo.Disponible {
		fmt.Printf("%s conserva el minuto %d en su historial. El título está retirado.\n", perfil.Nombre, minuto)
		return
	}
	if minuto == titulo.Duracion {
		fmt.Printf("%s completó %s.\n", perfil.Nombre, titulo.Titulo)
		return
	}
	fmt.Printf("%s puede continuar en el minuto %d de %d.\n", perfil.Nombre, minuto, titulo.Duracion)
}
