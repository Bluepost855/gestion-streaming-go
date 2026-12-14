package api_test

import (
	"encoding/json"
	"fmt"

	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Bluepost855/gestion-streaming-go/internal/api"
	"github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

func abrir(t *testing.T, ruta string) http.Handler {
	t.Helper()
	s, err := streaming.NuevoSistema(streaming.NuevoRepositorioJSON(ruta))
	if err != nil {
		t.Fatal(err)
	}
	return api.Nueva(s)
}

func llamar(s http.Handler, metodo, ruta, cuerpo string) (int, string, error) {
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	b := w.Body.String()
	if !json.Valid([]byte(b)) || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		return w.Code, b, fmt.Errorf("respuesta sin JSON válido")
	}
	return w.Code, b, nil
}
func caso(t *testing.T, s http.Handler, metodo, ruta, cuerpo string, esperado int, contiene string) {
	t.Helper()
	codigo, b, err := llamar(s, metodo, ruta, cuerpo)
	if err != nil || codigo != esperado || !strings.Contains(b, contiene) {
		t.Fatalf("%s %s: HTTP %d, %s, %v", metodo, ruta, codigo, b, err)
	}
}

func TestRecorridoHTTPYPersistencia(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "api.json")
	s := abrir(t, ruta)
	caso(t, s, "POST", "/peliculas", `{"id":"C01","titulo":"La ruta del agua","genero":"Documental","duracion":90}`, 201, `"ok":true`)
	caso(t, s, "GET", "/peliculas?q=DOCUMENTAL", "", 200, `"id":"C01"`)
	caso(t, s, "PATCH", "/peliculas/C01/titulo", `{"titulo":"La ruta del agua restaurada"}`, 200, `"ok":true`)
	caso(t, s, "POST", "/perfiles", `{"id":"P01","nombre":"Ana"}`, 201, `"ok":true`)
	caso(t, s, "POST", "/perfiles", `{"id":"P02","nombre":"Luis"}`, 201, `"ok":true`)
	caso(t, s, "POST", "/perfiles", `{"id":"P01","nombre":"Otra Ana"}`, 409, "duplicado")
	caso(t, s, "PUT", "/perfiles/P01/avances/C01", `{"minuto":35}`, 200, `"ok":true`)
	caso(t, s, "PUT", "/perfiles/P01/avances/C01", `{"minuto":95}`, 400, "entre 0 y 90")
	caso(t, s, "GET", "/perfiles/P01/avances/C01", "", 200, `"minuto":35`)
	caso(t, s, "GET", "/perfiles/P02/avances/C01", "", 200, `"tiene_avance":false`)
	caso(t, s, "PUT", "/peliculas/C01/disponibilidad", `{"disponible":false}`, 200, `"ok":true`)
	caso(t, s, "GET", "/peliculas?q=Documental", "", 200, "[]")
	caso(t, s, "GET", "/perfiles/P01/avances/C01", "", 409, "retirada")

	s = abrir(t, ruta)
	caso(t, s, "GET", "/perfiles/P01/historial", "", 200, `"minuto":35`)
	caso(t, s, "GET", "/peliculas?incluir_retiradas=true", "", 200, "restaurada")
	caso(t, s, "PUT", "/peliculas/C01/disponibilidad", `{"disponible":true}`, 200, "true")
	caso(t, s, "PUT", "/perfiles/P01/avances/C01", `{"minuto":90}`, 200, "true")
	caso(t, s, "GET", "/perfiles/P01/historial", "", 200, `"completada":true`)
}

func TestSolicitudesConcurrentesSinPerderAvances(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "concurrencia.json")
	s := abrir(t, ruta)
	caso(t, s, "POST", "/peliculas", `{"id":"C01","titulo":"La ruta del agua","genero":"Documental","duracion":90}`, 201, "true")
	const n = 12
	for i := 1; i <= n; i++ {
		caso(t, s, "POST", "/perfiles", fmt.Sprintf(`{"id":"P%02d","nombre":"Perfil %d"}`, i, i), 201, "true")
	}
	inicio := make(chan struct{})
	var grupo sync.WaitGroup
	for i := 1; i <= n; i++ {
		grupo.Add(1)
		go func(i int) {
			defer grupo.Done()
			<-inicio
			r := fmt.Sprintf("/perfiles/P%02d/avances/C01", i)
			c, b, err := llamar(s, "PUT", r, fmt.Sprintf(`{"minuto":%d}`, i))
			if c != 200 || err != nil {
				t.Errorf("P%02d: HTTP %d %s %v", i, c, b, err)
			}
		}(i)
	}
	close(inicio)
	grupo.Wait()

	s = abrir(t, ruta)
	for i := 1; i <= n; i++ {
		caso(t, s, "GET", fmt.Sprintf("/perfiles/P%02d/avances/C01", i), "", 200, fmt.Sprintf(`"minuto":%d,`, i))
	}
	t.Log("12 escrituras concurrentes y 12 avances recuperados después de reabrir el archivo")
}
