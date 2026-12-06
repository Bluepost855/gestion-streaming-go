package streaming

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Repositorio permite cambiar la persistencia sin cambiar las reglas del sistema.
// Cargar devuelve os.ErrNotExist cuando todavía no existe un estado guardado.
// Guardar debe conservar el estado anterior si devuelve un error.
type Repositorio interface {
	Cargar() (Datos, error)
	Guardar(Datos) error
}

type RepositorioMemoria struct{ datos *Datos }

func NuevoRepositorioMemoria() *RepositorioMemoria { return &RepositorioMemoria{} }
func copiarDatos(d Datos) Datos {
	d.Contenidos = append([]FichaContenido{}, d.Contenidos...)
	d.Perfiles = append([]FichaPerfil{}, d.Perfiles...)
	d.Avances = append([]Avance{}, d.Avances...)
	return d
}
func (r *RepositorioMemoria) Cargar() (Datos, error) {
	if r.datos == nil {
		return Datos{}, fs.ErrNotExist
	}
	return copiarDatos(*r.datos), nil
}
func (r *RepositorioMemoria) Guardar(d Datos) error {
	copia := copiarDatos(d)
	r.datos = &copia
	return nil
}

type RepositorioJSON struct{ ruta string }

func NuevoRepositorioJSON(ruta string) *RepositorioJSON { return &RepositorioJSON{ruta: ruta} }
func (r *RepositorioJSON) Cargar() (Datos, error) {
	var d Datos
	bytes, err := os.ReadFile(r.ruta)
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal(bytes, &d); err != nil {
		return d, fmt.Errorf("archivo JSON inválido: %w", err)
	}
	return d, nil
}
func (r *RepositorioJSON) Guardar(d Datos) error {
	bytes, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	directorio := filepath.Dir(r.ruta)
	if err := os.MkdirAll(directorio, 0755); err != nil {
		return err
	}
	// Primero se termina el archivo temporal en el mismo directorio. Si falla,
	// se devuelve el error y se conserva el archivo anterior y el estado en memoria.
	archivo, err := os.CreateTemp(directorio, ".streaming-*.tmp")
	if err != nil {
		return err
	}
	temporal := archivo.Name()
	defer os.Remove(temporal)
	if _, err := archivo.Write(bytes); err != nil {
		archivo.Close()
		return err
	}
	if err := archivo.Sync(); err != nil {
		archivo.Close()
		return err
	}
	if err := archivo.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporal, r.ruta); err != nil {
		return fmt.Errorf("guardar archivo: %w", err)
	}
	return nil
}

var _ Repositorio = (*RepositorioMemoria)(nil)
var _ Repositorio = (*RepositorioJSON)(nil)

func esArchivoNuevo(err error) bool { return errors.Is(err, fs.ErrNotExist) }
