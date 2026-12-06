package streaming

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

type claveAvance struct{ perfil, contenido string }
type estado struct {
	contenidos map[string]Contenido
	perfiles   map[string]Perfil
	avances    map[claveAvance]int
}
type Sistema struct {
	mu          sync.Mutex
	repositorio Repositorio
	estado      estado
}

func NuevoSistema(repositorio Repositorio) (*Sistema, error) {
	if repositorio == nil {
		return nil, &ErrorValidacion{"repositorio", "es obligatorio"}
	}
	datos, err := repositorio.Cargar()
	if esArchivoNuevo(err) {
		datos = Datos{Version: 1}
	} else if err != nil {
		return nil, err
	}
	e, err := reconstruir(datos)
	if err != nil {
		return nil, err
	}
	return &Sistema{repositorio: repositorio, estado: e}, nil
}

// También valida lo leído de disco. Un archivo válido como JSON todavía puede
// contener IDs duplicados, referencias inexistentes o posiciones fuera de rango.
func reconstruir(d Datos) (estado, error) {
	e := estado{map[string]Contenido{}, map[string]Perfil{}, map[claveAvance]int{}}
	if d.Version != 1 {
		return e, fmt.Errorf("versión de datos no compatible: %d", d.Version)
	}
	for _, ficha := range d.Contenidos {
		c, err := NuevoContenido(ficha.ID, ficha.Titulo, ficha.Genero, ficha.Duracion)
		if err != nil {
			return e, err
		}
		if _, ok := e.contenidos[c.id]; ok {
			return e, fmt.Errorf("%w: %s", ErrDuplicado, c.id)
		}
		c.SetDisponible(ficha.Disponible)
		e.contenidos[c.id] = c
	}
	for _, ficha := range d.Perfiles {
		p, err := NuevoPerfil(ficha.ID, ficha.Nombre)
		if err != nil {
			return e, err
		}
		if _, ok := e.perfiles[p.id]; ok {
			return e, fmt.Errorf("%w: %s", ErrDuplicado, p.id)
		}
		e.perfiles[p.id] = p
	}
	for _, avance := range d.Avances {
		c, existeContenido := e.contenidos[avance.ContenidoID]
		_, existePerfil := e.perfiles[avance.PerfilID]
		if !existeContenido || !existePerfil {
			return e, fmt.Errorf("historial: %w", ErrNoExiste)
		}
		if avance.Minuto < 0 || avance.Minuto > c.duracion {
			return e, &ErrorValidacion{"historial", "minuto fuera de rango"}
		}
		clave := claveAvance{avance.PerfilID, avance.ContenidoID}
		if _, ok := e.avances[clave]; ok {
			return e, fmt.Errorf("historial: %w", ErrDuplicado)
		}
		// Un título retirado mantiene su historial y puede recuperarse desde disco.
		e.avances[clave] = avance.Minuto
	}
	return e, nil
}

func (e estado) datos() Datos {
	d := Datos{Version: 1, Contenidos: []FichaContenido{}, Perfiles: []FichaPerfil{}, Avances: []Avance{}}
	for _, c := range e.contenidos {
		d.Contenidos = append(d.Contenidos, FichaContenido{c.id, c.titulo, c.genero, c.duracion, c.disponible})
	}
	for _, p := range e.perfiles {
		d.Perfiles = append(d.Perfiles, FichaPerfil{p.id, p.nombre})
	}
	for k, m := range e.avances {
		d.Avances = append(d.Avances, Avance{k.perfil, k.contenido, m})
	}
	sort.Slice(d.Contenidos, func(i, j int) bool { return d.Contenidos[i].ID < d.Contenidos[j].ID })
	sort.Slice(d.Perfiles, func(i, j int) bool { return d.Perfiles[i].ID < d.Perfiles[j].ID })
	sort.Slice(d.Avances, func(i, j int) bool {
		if d.Avances[i].PerfilID == d.Avances[j].PerfilID {
			return d.Avances[i].ContenidoID < d.Avances[j].ContenidoID
		}
		return d.Avances[i].PerfilID < d.Avances[j].PerfilID
	})
	return d
}

// Se modifica una copia y se publica solo después de guardarla. Así, un error
// de validación o de escritura evita confirmar cambios parciales al usuario.
func (s *Sistema) modificar(cambio func(*estado) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	candidato, err := reconstruir(s.estado.datos())
	if err != nil {
		return err
	}
	if err := cambio(&candidato); err != nil {
		return err
	}
	if err := s.repositorio.Guardar(candidato.datos()); err != nil {
		return fmt.Errorf("cambio sin guardar: %w", err)
	}
	s.estado = candidato
	return nil
}

func (s *Sistema) RegistrarContenido(id, titulo, genero string, duracion int) error {
	c, err := NuevoContenido(id, titulo, genero, duracion)
	if err != nil {
		return err
	}
	return s.modificar(func(e *estado) error {
		if _, ok := e.contenidos[c.id]; ok {
			return fmt.Errorf("%w: %s", ErrDuplicado, c.id)
		}
		e.contenidos[c.id] = c
		return nil
	})
}
func (s *Sistema) RegistrarPerfil(id, nombre string) error {
	p, err := NuevoPerfil(id, nombre)
	if err != nil {
		return err
	}
	return s.modificar(func(e *estado) error {
		if _, ok := e.perfiles[p.id]; ok {
			return fmt.Errorf("%w: %s", ErrDuplicado, p.id)
		}
		e.perfiles[p.id] = p
		return nil
	})
}
func (s *Sistema) CambiarDisponibilidad(id string, disponible bool) error {
	return s.modificar(func(e *estado) error {
		c, ok := e.contenidos[id]
		if !ok {
			return fmt.Errorf("contenido %s: %w", id, ErrNoExiste)
		}
		c.SetDisponible(disponible)
		e.contenidos[id] = c
		return nil
	})
}
func (s *Sistema) RenombrarContenido(id, titulo string) error {
	return s.modificar(func(e *estado) error {
		c, ok := e.contenidos[id]
		if !ok {
			return fmt.Errorf("contenido %s: %w", id, ErrNoExiste)
		}
		if err := c.SetTitulo(titulo); err != nil {
			return err
		}
		e.contenidos[id] = c
		return nil
	})
}
func (s *Sistema) Buscar(consulta string, incluirRetirados bool) []Contenido {
	s.mu.Lock()
	defer s.mu.Unlock()
	consulta = strings.ToLower(strings.TrimSpace(consulta))
	resultado := []Contenido{}
	for _, c := range s.estado.contenidos {
		coincide := strings.Contains(strings.ToLower(c.titulo), consulta) || strings.Contains(strings.ToLower(c.genero), consulta)
		if coincide && (incluirRetirados || c.disponible) {
			resultado = append(resultado, c)
		}
	}
	sort.Slice(resultado, func(i, j int) bool { return resultado[i].id < resultado[j].id })
	return resultado
}
func (s *Sistema) Perfiles() []Perfil {
	s.mu.Lock()
	defer s.mu.Unlock()
	perfiles := []Perfil{}
	for _, p := range s.estado.perfiles {
		perfiles = append(perfiles, p)
	}
	sort.Slice(perfiles, func(i, j int) bool { return perfiles[i].id < perfiles[j].id })
	return perfiles
}
func (s *Sistema) Perfil(id string) (Perfil, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.estado.perfiles[id]
	if !ok {
		return Perfil{}, fmt.Errorf("perfil %s: %w", id, ErrNoExiste)
	}
	return p, nil
}
func (s *Sistema) Pausar(perfilID, contenidoID string, minuto int) error {
	return s.modificar(func(e *estado) error {
		if _, ok := e.perfiles[perfilID]; !ok {
			return fmt.Errorf("perfil %s: %w", perfilID, ErrNoExiste)
		}
		c, ok := e.contenidos[contenidoID]
		if !ok {
			return fmt.Errorf("contenido %s: %w", contenidoID, ErrNoExiste)
		}
		if err := c.ValidarMinuto(minuto); err != nil {
			return err
		}
		e.avances[claveAvance{perfilID, contenidoID}] = minuto
		return nil
	})
}

type Reproduccion struct {
	Contenido   Contenido
	Minuto      int
	TieneAvance bool
}

func (s *Sistema) Reanudar(perfilID, contenidoID string) (Reproduccion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.estado.perfiles[perfilID]; !ok {
		return Reproduccion{}, fmt.Errorf("perfil %s: %w", perfilID, ErrNoExiste)
	}
	c, ok := s.estado.contenidos[contenidoID]
	if !ok {
		return Reproduccion{}, fmt.Errorf("contenido %s: %w", contenidoID, ErrNoExiste)
	}
	if !c.disponible {
		return Reproduccion{}, fmt.Errorf("%w: %s", ErrRetirado, contenidoID)
	}
	minuto, existe := s.estado.avances[claveAvance{perfilID, contenidoID}]
	return Reproduccion{c, minuto, existe}, nil
}

type EntradaHistorial struct {
	Contenido Contenido
	Minuto    int
}

func (s *Sistema) Historial(perfilID string) ([]EntradaHistorial, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.estado.perfiles[perfilID]; !ok {
		return nil, fmt.Errorf("perfil %s: %w", perfilID, ErrNoExiste)
	}
	historial := []EntradaHistorial{}
	for k, m := range s.estado.avances {
		if k.perfil == perfilID {
			historial = append(historial, EntradaHistorial{s.estado.contenidos[k.contenido], m})
		}
	}
	sort.Slice(historial, func(i, j int) bool { return historial[i].Contenido.id < historial[j].Contenido.id })
	return historial, nil
}
func (s *Sistema) CargarEjemplos() error {
	return s.modificar(func(e *estado) error {
		if len(e.contenidos) > 0 || len(e.perfiles) > 0 || len(e.avances) > 0 {
			return &ErrorValidacion{"ejemplos", "requieren un sistema vacío"}
		}
		a, _ := NuevoContenido("C01", "La ruta del agua", "Documental", 90)
		b, _ := NuevoContenido("C02", "Cielo de páramo", "Drama", 76)
		ana, _ := NuevoPerfil("P01", "Ana")
		luis, _ := NuevoPerfil("P02", "Luis")
		e.contenidos[a.id], e.contenidos[b.id] = a, b
		e.perfiles[ana.id], e.perfiles[luis.id] = ana, luis
		return nil
	})
}
