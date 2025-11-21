package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

//////////////////////////////////////////////////////
//  GOROUTINE DE MECÁNICO (WORKER)
//////////////////////////////////////////////////////

func (m *Mecanico) Trabajar(cola <-chan SolicitudAtencion, notificaciones chan<- Notificacion, wg *sync.WaitGroup) {
	defer wg.Done()

	var base time.Duration

	switch m.Especialidad {
	case "mecanica":
		base = TiempoMecanica
	case "electrica":
		base = TiempoElectrica
	case "carroceria":
		base = TiempoCarroceria
	default:
		return
	}

	for sol := range cola {
		tiempo := base + time.Duration(rand.Intn(int(base/2)))

		fmt.Printf("[MEC-%d/%s] Atiende %s durante %v\n",
			m.ID, m.Especialidad, sol.Matricula, tiempo)

		time.Sleep(tiempo)

		// 80% cerradas
		estado := "CONTINUA"
		if rand.Intn(100) < 80 {
			estado = "CERRADA"
		}

		notificaciones <- Notificacion{
			Matricula:       sol.Matricula,
			TipoIncidencia:  sol.TipoIncidencia,
			MecanicoID:      m.ID,
			TiempoTrabajado: tiempo,
			Estado:          estado,
		}
	}
}

//////////////////////////////////////////////////////
//  CONSTRUCTOR DEL TALLER
//////////////////////////////////////////////////////

func NuevoTaller(numM, numE, numC int) *Taller {
	t := &Taller{
		ColaLlegadas:     make(chan SolicitudAtencion, 50),
		TareasMecanica:   make(chan SolicitudAtencion, 10),
		TareasElectrica:  make(chan SolicitudAtencion, 10),
		TareasCarroceria: make(chan SolicitudAtencion, 10),
		Notificaciones:   make(chan Notificacion, 20),
		Tiempos:          NuevoEstadoGlobal(),
	}

	// Crear mecánicos iniciales
	for i := 0; i < numM; i++ {
		t.Contratar("mecanica")
	}
	for i := 0; i < numE; i++ {
		t.Contratar("electrica")
	}
	for i := 0; i < numC; i++ {
		t.Contratar("carroceria")
	}

	// Lanzar el gestor central
	t.wg.Add(1)
	go t.Gestor()

	return t
}

//////////////////////////////////////////////////////
//  CONTRATACIÓN DE MECÁNICO (crea un worker)
//////////////////////////////////////////////////////

func (t *Taller) Contratar(esp string) {
	t.MutexID.Lock()
	t.NextID++
	id := t.NextID
	t.MutexID.Unlock()

	m := Mecanico{
		ID:           id,
		Especialidad: esp,
		Activo:       true,
	}

	t.Mecanicos.Store(id, m)

	var canal chan SolicitudAtencion
	switch esp {
	case "mecanica": canal = t.TareasMecanica
	case "electrica": canal = t.TareasElectrica
	case "carroceria": canal = t.TareasCarroceria
	}

	t.wg.Add(1)
	go m.Trabajar(canal, t.Notificaciones, &t.wg)

	fmt.Printf("[CONTRATADO] Mec-%d (%s)\n", id, esp)
}

//////////////////////////////////////////////////////
//  SIMULADOR DE LLEGADA DE COCHES
//////////////////////////////////////////////////////

func (t *Taller) GenerarCoches(n int, delay time.Duration) {
	t.CochesTotales = n

	tipos := []string{"mecanica", "electrica", "carroceria"}

	go func() {
		for i := 1; i <= n; i++ {
			tipo := tipos[rand.Intn(len(tipos))]
			mat := fmt.Sprintf("CAR-%03d", i)

			fmt.Printf("[LLEGADA] %s (%s)\n", mat, tipo)

			t.ColaLlegadas <- SolicitudAtencion{
				Matricula:      mat,
				TipoIncidencia: tipo,
			}

			time.Sleep(delay)
		}
		close(t.ColaLlegadas)
	}()
}

//////////////////////////////////////////////////////
//  GESTOR CENTRAL
//////////////////////////////////////////////////////

func (t *Taller) Gestor() {
	defer t.wg.Done()

	finalizados := 0
	cola := t.ColaLlegadas

	for {
		select {

		// 1) LLEGAN COCHES
		case sol, ok := <-cola:
			if !ok {
				cola = nil
				close(t.TareasMecanica)
				close(t.TareasElectrica)
				close(t.TareasCarroceria)
				continue
			}
			t.Asignar(sol)

		// 2) RECIBE REPORTES DE LOS MECÁNICOS
		case notif := <-t.Notificaciones:
			total := t.Tiempos.SumarTiempo(notif.Matricula, notif.TiempoTrabajado)

			if notif.Estado == "CERRADA" {
				finalizados++
				t.Tiempos.Eliminar(notif.Matricula)
			} else if total > UmbralPrioridad {
				fmt.Printf("[PRIORIDAD] %s supera %v → reforzando\n", notif.Matricula, UmbralPrioridad)
				t.Asignar(notif.SolicitudAtencion())
			}

			// FIN TOTAL
			if cola == nil && finalizados == t.CochesTotales {
				close(t.Notificaciones)
				return
			}
		}
	}
}

//////////////////////////////////////////////////////
// ASIGNAR COCHE AL CANAL CORRECTO
//////////////////////////////////////////////////////

func (n Notificacion) SolicitudAtencion() SolicitudAtencion {
	return SolicitudAtencion{
		Matricula:      n.Matricula,
		TipoIncidencia: n.TipoIncidencia,
	}
}

func (t *Taller) Asignar(sol SolicitudAtencion) {
	var canal chan SolicitudAtencion

	switch sol.TipoIncidencia {
	case "mecanica": canal = t.TareasMecanica
	case "electrica": canal = t.TareasElectrica
	case "carroceria": canal = t.TareasCarroceria
	}

	select {
	case canal <- sol:
	default:
		// Especialidad saturada → contratar refuerzo
		fmt.Printf("[REFUERZO] Contratando nuevo mecánico de %s\n", sol.TipoIncidencia)
		t.Contratar(sol.TipoIncidencia)
		canal <- sol
	}
}
