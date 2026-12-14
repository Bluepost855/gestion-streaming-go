package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/Bluepost855/gestion-streaming-go/internal/api"
	"github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

func main() {
	puerto := flag.String("puerto", "8080", "puerto HTTP local")
	ruta := flag.String("datos", "datos/api.json", "archivo JSON del servidor")
	ejemplos := flag.Bool("ejemplos", false, "cargar películas y perfiles de ejemplo en un archivo vacío")
	flag.Parse()

	sistema, err := streaming.NuevoSistema(streaming.NuevoRepositorioJSON(*ruta))
	if err != nil {
		log.Fatal(err)
	}
	if *ejemplos {
		if err := sistema.CargarEjemplos(); err != nil {
			log.Fatal(err)
		}
	}
	// net/http atiende las conexiones en goroutines. Todas comparten un Sistema,
	// que sincroniza el acceso al estado y confirma cada escritura después de guardarla.
	s := &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", *puerto),
		Handler:           api.Nueva(sistema),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("API de streaming en http://%s (datos: %s)", s.Addr, *ruta)
	log.Fatal(s.ListenAndServe())
}
