package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

type API struct{ sistema *streaming.Sistema }

func Nueva(s *streaming.Sistema) http.Handler {
	a := API{s}
	m := http.NewServeMux()
	m.HandleFunc("GET /peliculas", a.buscar)
	m.HandleFunc("POST /peliculas", a.registrarPelicula)
	m.HandleFunc("PATCH /peliculas/{id}/titulo", a.renombrar)
	m.HandleFunc("PUT /peliculas/{id}/disponibilidad", a.disponibilidad)
	m.HandleFunc("POST /perfiles", a.registrarPerfil)
	m.HandleFunc("GET /perfiles/{perfil}/historial", a.historial)
	m.HandleFunc("GET /perfiles/{perfil}/avances/{pelicula}", a.reanudar)
	m.HandleFunc("PUT /perfiles/{perfil}/avances/{pelicula}", a.pausar)
	return m
}

func jsonRespuesta(w http.ResponseWriter, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		log.Printf("escribir respuesta: %v", err)
	}
}

func fallo(w http.ResponseWriter, estado int, mensaje string) {
	jsonRespuesta(w, estado, map[string]string{"error": mensaje})
}

func errorDominio(w http.ResponseWriter, err error) {
	var validacion *streaming.ErrorValidacion
	switch {
	case errors.As(err, &validacion):
		fallo(w, 400, err.Error())
	case errors.Is(err, streaming.ErrNoExiste):
		fallo(w, 404, err.Error())
	case errors.Is(err, streaming.ErrDuplicado), errors.Is(err, streaming.ErrRetirado):
		fallo(w, 409, err.Error())
	default:
		log.Printf("operación de streaming: %v", err)
		fallo(w, 500, "No se pudo completar la operación")
	}
}

func leer(w http.ResponseWriter, r *http.Request, destino any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	err := d.Decode(destino)
	if err == nil && d.Decode(new(any)) == io.EOF {
		return true
	}
	fallo(w, 400, "Se requiere un único objeto JSON válido de hasta 64 KiB")
	return false
}

func ficha(c streaming.Contenido) streaming.FichaContenido {
	return streaming.FichaContenido{
		ID: c.ID(), Titulo: c.Titulo(), Genero: c.Genero(),
		Duracion: c.Duracion(), Disponible: c.Disponible(),
	}
}

func (a API) buscar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	incluir := false
	if q.Has("incluir_retiradas") {
		var err error
		incluir, err = strconv.ParseBool(q.Get("incluir_retiradas"))
		if err != nil {
			fallo(w, 400, "incluir_retiradas debe ser un valor booleano")
			return
		}
	}
	peliculas := a.sistema.Buscar(q.Get("q"), incluir)
	lista := make([]streaming.FichaContenido, 0, len(peliculas))
	for _, c := range peliculas {
		lista = append(lista, ficha(c))
	}
	jsonRespuesta(w, 200, lista)
}

func (a API) registrarPelicula(w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ID       string `json:"id"`
		Titulo   string `json:"titulo"`
		Genero   string `json:"genero"`
		Duracion int    `json:"duracion"`
	}
	if !leer(w, r, &req) {
		return
	}
	if req == nil {
		fallo(w, 400, "Indica los datos de la película")
		return
	}
	resultado(w, 201, a.sistema.RegistrarContenido(req.ID, req.Titulo, req.Genero, req.Duracion))
}

func (a API) renombrar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Titulo string `json:"titulo"`
	}
	if !leer(w, r, &req) {
		return
	}
	resultado(w, 200, a.sistema.RenombrarContenido(r.PathValue("id"), req.Titulo))
}

func (a API) disponibilidad(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Disponible *bool `json:"disponible"`
	}
	if !leer(w, r, &req) {
		return
	}
	if req.Disponible == nil {
		fallo(w, 400, "Indica disponible como true o false")
		return
	}
	resultado(w, 200, a.sistema.CambiarDisponibilidad(r.PathValue("id"), *req.Disponible))
}

func (a API) registrarPerfil(w http.ResponseWriter, r *http.Request) {
	var req streaming.FichaPerfil
	if !leer(w, r, &req) {
		return
	}
	resultado(w, 201, a.sistema.RegistrarPerfil(req.ID, req.Nombre))
}

func (a API) pausar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Minuto *int `json:"minuto"`
	}
	if !leer(w, r, &req) {
		return
	}
	if req.Minuto == nil {
		fallo(w, 400, "Indica el minuto de pausa")
		return
	}
	resultado(w, 200, a.sistema.Pausar(r.PathValue("perfil"), r.PathValue("pelicula"), *req.Minuto))
}

func resultado(w http.ResponseWriter, estado int, err error) {
	if err != nil {
		errorDominio(w, err)
		return
	}
	jsonRespuesta(w, estado, map[string]bool{"ok": true})
}

type posicion struct {
	Pelicula   streaming.FichaContenido `json:"pelicula"`
	Minuto     int                      `json:"minuto"`
	Completada bool                     `json:"completada"`
}

func (a API) reanudar(w http.ResponseWriter, r *http.Request) {
	m, err := a.sistema.Reanudar(r.PathValue("perfil"), r.PathValue("pelicula"))
	if err != nil {
		errorDominio(w, err)
		return
	}
	jsonRespuesta(w, 200, struct {
		posicion
		TieneAvance bool `json:"tiene_avance"`
	}{posicion{ficha(m.Contenido), m.Minuto, m.Minuto == m.Contenido.Duracion()}, m.TieneAvance})
}

func (a API) historial(w http.ResponseWriter, r *http.Request) {
	h, err := a.sistema.Historial(r.PathValue("perfil"))
	if err != nil {
		errorDominio(w, err)
		return
	}
	lista := make([]posicion, 0, len(h))
	for _, e := range h {
		lista = append(lista, posicion{ficha(e.Contenido), e.Minuto, e.Minuto == e.Contenido.Duracion()})
	}
	jsonRespuesta(w, 200, lista)
}
