package streaming

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNoExiste  = errors.New("registro inexistente")
	ErrDuplicado = errors.New("identificador duplicado")
	ErrRetirado  = errors.New("película retirada")
)

// ErrorValidacion conserva el campo que falló para que la consola pueda explicarlo.
type ErrorValidacion struct{ Campo, Motivo string }

func (e *ErrorValidacion) Error() string { return e.Campo + ": " + e.Motivo }

type Contenido struct {
	id, titulo, genero string
	duracion           int
	disponible         bool
}

func NuevoContenido(id, titulo, genero string, duracion int) (Contenido, error) {
	c := Contenido{id: strings.TrimSpace(id), disponible: true}
	if c.id == "" {
		return Contenido{}, &ErrorValidacion{"ID", "debe tener un valor"}
	}
	if err := c.SetTitulo(titulo); err != nil {
		return Contenido{}, err
	}
	c.genero = strings.TrimSpace(genero)
	if c.genero == "" {
		return Contenido{}, &ErrorValidacion{"género", "debe tener un valor"}
	}
	if duracion <= 0 {
		return Contenido{}, &ErrorValidacion{"duración", "debe ser mayor que cero"}
	}
	c.duracion = duracion
	return c, nil
}
func (c Contenido) ID() string       { return c.id }
func (c Contenido) Titulo() string   { return c.titulo }
func (c Contenido) Genero() string   { return c.genero }
func (c Contenido) Duracion() int    { return c.duracion }
func (c Contenido) Disponible() bool { return c.disponible }
func (c *Contenido) SetTitulo(titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return &ErrorValidacion{"título", "debe tener un valor"}
	}
	c.titulo = titulo
	return nil
}
func (c *Contenido) SetDisponible(disponible bool) { c.disponible = disponible }
func (c Contenido) ValidarMinuto(minuto int) error {
	if !c.disponible {
		return fmt.Errorf("%w: %s", ErrRetirado, c.id)
	}
	if minuto < 0 || minuto > c.duracion {
		return &ErrorValidacion{"minuto", fmt.Sprintf("debe estar entre 0 y %d", c.duracion)}
	}
	return nil
}

type Perfil struct{ id, nombre string }

func NuevoPerfil(id, nombre string) (Perfil, error) {
	p := Perfil{strings.TrimSpace(id), strings.TrimSpace(nombre)}
	if p.id == "" || p.nombre == "" {
		return Perfil{}, &ErrorValidacion{"perfil", "ID y nombre son obligatorios"}
	}
	return p, nil
}
func (p Perfil) ID() string     { return p.id }
func (p Perfil) Nombre() string { return p.nombre }

// Las representaciones exportadas se usan para transportar y guardar datos.
// Al cargarlas se reconstruyen los objetos con sus constructores y validaciones.
type FichaContenido struct {
	ID         string `json:"id"`
	Titulo     string `json:"titulo"`
	Genero     string `json:"genero"`
	Duracion   int    `json:"duracion"`
	Disponible bool   `json:"disponible"`
}
type FichaPerfil struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}
type Avance struct {
	PerfilID    string `json:"perfil_id"`
	ContenidoID string `json:"contenido_id"`
	Minuto      int    `json:"minuto"`
}
type Datos struct {
	Version    int              `json:"version"`
	Contenidos []FichaContenido `json:"contenidos"`
	Perfiles   []FichaPerfil    `json:"perfiles"`
	Avances    []Avance         `json:"avances"`
}
