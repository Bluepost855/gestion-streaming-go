package streaming

import "strings"

type Contenido struct {
	ID         string
	Titulo     string
	Genero     string
	Duracion   int // minutos
	Disponible bool
}

type Perfil struct {
	ID     string
	Nombre string
}

type ClaveAvance struct {
	PerfilID    string
	ContenidoID string
}

// BuscarDisponibles devuelve los títulos visibles que coinciden por nombre o género.
func BuscarDisponibles(catalogo []Contenido, consulta string) []Contenido {
	consulta = strings.ToLower(strings.TrimSpace(consulta))
	var resultados []Contenido
	for _, titulo := range catalogo {
		if titulo.Disponible &&
			(strings.Contains(strings.ToLower(titulo.Titulo), consulta) ||
				strings.Contains(strings.ToLower(titulo.Genero), consulta)) {
			resultados = append(resultados, titulo)
		}
	}
	return resultados
}

func BuscarPerfil(perfiles []Perfil, id string) (Perfil, bool) {
	for _, perfil := range perfiles {
		if perfil.ID == id {
			return perfil, true
		}
	}
	return Perfil{}, false
}

func BuscarContenido(catalogo []Contenido, id string) (Contenido, bool) {
	for _, titulo := range catalogo {
		if titulo.ID == id {
			return titulo, true
		}
	}
	return Contenido{}, false
}

// CambiarDisponibilidad devuelve un catálogo actualizado sin alterar el de entrada.
func CambiarDisponibilidad(catalogo []Contenido, id string, disponible bool) ([]Contenido, bool) {
	for i, titulo := range catalogo {
		if titulo.ID == id {
			actualizado := append([]Contenido(nil), catalogo...)
			actualizado[i].Disponible = disponible
			return actualizado, true
		}
	}
	return catalogo, false
}

// CalcularAvance valida la regla antes de que la consola guarde el cambio.
func CalcularAvance(titulo Contenido, minuto int) (int, bool) {
	if !titulo.Disponible || titulo.Duracion <= 0 || minuto < 0 || minuto > titulo.Duracion {
		return 0, false
	}
	return minuto, true
}
