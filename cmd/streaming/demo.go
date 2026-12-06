package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Bluepost855/gestion-streaming-go/internal/streaming"
)

func demostrar() error {
	carpeta, err := os.MkdirTemp("", "streaming-demo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(carpeta)
	ruta := filepath.Join(carpeta, "sistema.json")
	opciones := []struct {
		nombre string
		repo   streaming.Repositorio
	}{
		{"MEMORIA", streaming.NuevoRepositorioMemoria()},
		{"JSON", streaming.NuevoRepositorioJSON(ruta)},
	}
	for _, opcion := range opciones {
		fmt.Println("\nMISMO FLUJO CON", opcion.nombre)
		s, err := streaming.NuevoSistema(opcion.repo)
		if err != nil {
			return err
		}
		if err := s.CargarEjemplos(); err != nil {
			return err
		}
		fmt.Println("Documentales disponibles:", len(s.Buscar("documental", false)))
		if err := s.Pausar("P01", "C01", 35); err != nil {
			return err
		}
		fmt.Println("Ana guarda minuto 35 de 90.")
		if err := s.Pausar("P01", "C01", 95); err != nil {
			fmt.Println("Rechazo esperado:", err)
		} else {
			return fmt.Errorf("se aceptó el minuto 95")
		}
		r, err := s.Reanudar("P01", "C01")
		if err != nil {
			return err
		}
		if r.Minuto != 35 {
			return fmt.Errorf("se perdió el avance anterior")
		}
		fmt.Println("Ana conserva minuto:", r.Minuto)
		luis, err := s.Reanudar("P02", "C01")
		if err != nil {
			return err
		}
		fmt.Printf("Luis inicia en %d, avance previo=%t.\n", luis.Minuto, luis.TieneAvance)
		if err := s.RegistrarPerfil("P01", "Otra persona"); err != nil {
			fmt.Println("Rechazo esperado:", err)
		} else {
			return fmt.Errorf("se aceptó ID duplicado")
		}
		if err := s.CambiarDisponibilidad("C01", false); err != nil {
			return err
		}
		fmt.Println("Documentales después del retiro:", len(s.Buscar("documental", false)))
		if _, err := s.Reanudar("P01", "C01"); err != nil {
			fmt.Println("Bloqueo esperado:", err)
		} else {
			return fmt.Errorf("se reanudó un título retirado")
		}
		// Se crea otra instancia para mostrar que se recupera el estado del repositorio.
		if opcion.nombre == "JSON" {
			opcion.repo = streaming.NuevoRepositorioJSON(ruta)
		}
		recuperado, err := streaming.NuevoSistema(opcion.repo)
		if err != nil {
			return err
		}
		h, err := recuperado.Historial("P01")
		if err != nil {
			return err
		}
		if len(h) != 1 || h[0].Minuto != 35 || h[0].Contenido.Disponible() {
			return fmt.Errorf("recuperación inconsistente")
		}
		fmt.Println("Nueva instancia: historial conserva 35/90 y estado retirado.")
		if err := recuperado.CambiarDisponibilidad("C01", true); err != nil {
			return err
		}
		if err := recuperado.Pausar("P01", "C01", 90); err != nil {
			return err
		}
		fmt.Println("Al volver a habilitar el título, Ana registra 90/90: completada.")
	}
	fmt.Println("\nDEMOSTRACIÓN COMPLETADA. Datos de trabajo conservados en su ubicación original.")
	return nil
}
