package streaming_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	s "github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

func sistema(t *testing.T, repo s.Repositorio) *s.Sistema {
	t.Helper()
	sistema, err := s.NuevoSistema(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := sistema.CargarEjemplos(); err != nil {
		t.Fatal(err)
	}
	return sistema
}
func TestMinutosInvalidosConservanAvance(t *testing.T) {
	sistema := sistema(t, s.NuevoRepositorioMemoria())
	if err := sistema.Pausar("P01", "C01", 35); err != nil {
		t.Fatal(err)
	}
	for _, minuto := range []int{-1, 95} {
		var v *s.ErrorValidacion
		if err := sistema.Pausar("P01", "C01", minuto); !errors.As(err, &v) {
			t.Fatalf("esperaba validación: %v", err)
		}
	}
	r, err := sistema.Reanudar("P01", "C01")
	if err != nil || r.Minuto != 35 {
		t.Fatalf("avance %v error %v", r, err)
	}
	luis, err := sistema.Reanudar("P02", "C01")
	if err != nil || luis.TieneAvance || luis.Minuto != 0 {
		t.Fatal("historial compartido")
	}
}
func TestLimitesYRetiro(t *testing.T) {
	sistema := sistema(t, s.NuevoRepositorioMemoria())
	for _, minuto := range []int{0, 90} {
		if err := sistema.Pausar("P01", "C01", minuto); err != nil {
			t.Fatal(err)
		}
	}
	if err := sistema.CambiarDisponibilidad("C01", false); err != nil {
		t.Fatal(err)
	}
	if len(sistema.Buscar("DOCUMENTAL", false)) != 0 {
		t.Fatal("título retirado visible")
	}
	if _, err := sistema.Reanudar("P01", "C01"); !errors.Is(err, s.ErrRetirado) {
		t.Fatal(err)
	}
	h, err := sistema.Historial("P01")
	if err != nil || len(h) != 1 || h[0].Minuto != 90 {
		t.Fatal("se perdió el historial")
	}
}
func TestRegistrosYEncapsulacion(t *testing.T) {
	sistema := sistema(t, s.NuevoRepositorioMemoria())
	if err := sistema.RegistrarPerfil(" P01 ", "Otra Ana"); !errors.Is(err, s.ErrDuplicado) {
		t.Fatal(err)
	}
	if err := sistema.RegistrarContenido("C01", "Otro título", "Drama", 10); !errors.Is(err, s.ErrDuplicado) {
		t.Fatal(err)
	}
	if err := sistema.RegistrarContenido("C03", " ", "Drama", 10); err == nil {
		t.Fatal("título vacío")
	}
	if err := sistema.RegistrarContenido("C03", "Prueba", "Drama", 0); err == nil {
		t.Fatal("duración cero")
	}
	copia := sistema.Buscar("agua", false)[0]
	if err := copia.SetTitulo("Copia externa"); err != nil {
		t.Fatal(err)
	}
	if sistema.Buscar("agua", false)[0].Titulo() != "La ruta del agua" {
		t.Fatal("se modificó el catálogo desde fuera")
	}
	if err := sistema.RenombrarContenido("C01", " "); err == nil {
		t.Fatal("se aceptó renombre vacío")
	}
	if _, err := sistema.Perfil("P99"); !errors.Is(err, s.ErrNoExiste) {
		t.Fatal(err)
	}
	if err := sistema.Pausar("P99", "C01", 1); !errors.Is(err, s.ErrNoExiste) {
		t.Fatal(err)
	}
	if err := sistema.Pausar("P01", "C99", 1); !errors.Is(err, s.ErrNoExiste) {
		t.Fatal(err)
	}
}
func TestJSONRecuperaCatalogoPerfilesEHistorial(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "datos.json")
	sistema := sistema(t, s.NuevoRepositorioJSON(ruta))
	if err := sistema.RegistrarContenido("C03", "Película nueva", "Comedia", 80); err != nil {
		t.Fatal(err)
	}
	if err := sistema.RegistrarPerfil("P03", "María"); err != nil {
		t.Fatal(err)
	}
	if err := sistema.Pausar("P03", "C03", 12); err != nil {
		t.Fatal(err)
	}
	if err := sistema.CambiarDisponibilidad("C03", false); err != nil {
		t.Fatal(err)
	}
	recuperado, err := s.NuevoSistema(s.NuevoRepositorioJSON(ruta))
	if err != nil {
		t.Fatal(err)
	}
	h, err := recuperado.Historial("P03")
	if err != nil || len(h) != 1 || h[0].Minuto != 12 || h[0].Contenido.Disponible() {
		t.Fatal("recuperación incompleta")
	}
}

type repositorioFallido struct{ s.Repositorio }

func (r repositorioFallido) Guardar(s.Datos) error { return errors.New("disco de prueba lleno") }
func TestFalloDeDiscoNoConfirmaCambios(t *testing.T) {
	memoria := s.NuevoRepositorioMemoria()
	base := sistema(t, memoria)
	if err := base.Pausar("P01", "C01", 35); err != nil {
		t.Fatal(err)
	}
	fallido, err := s.NuevoSistema(repositorioFallido{memoria})
	if err != nil {
		t.Fatal(err)
	}
	if err := fallido.Pausar("P01", "C01", 40); err == nil {
		t.Fatal("error de disco ignorado")
	}
	r, err := fallido.Reanudar("P01", "C01")
	if err != nil || r.Minuto != 35 {
		t.Fatal("se confirmó un avance sin guardar")
	}
}
func TestArchivoInvalidoNoSeSobrescribe(t *testing.T) {
	for _, contenido := range []string{`{roto`, `{"version":2}`, `{"version":1,"avances":[{"perfil_id":"P01","contenido_id":"C01","minuto":35}]}`} {
		ruta := filepath.Join(t.TempDir(), "datos.json")
		if err := os.WriteFile(ruta, []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.NuevoSistema(s.NuevoRepositorioJSON(ruta)); err == nil {
			t.Fatal("archivo inválido aceptado")
		}
		bytes, err := os.ReadFile(ruta)
		if err != nil || string(bytes) != contenido {
			t.Fatal("archivo inválido sobrescrito")
		}
	}
}
