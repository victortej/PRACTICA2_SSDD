package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

//
// === Tipos mínimos para las simulaciones de test ===
//
// OJO: Esto es solo para que los tests compilen y funcionen de forma
// independiente del resto de tu práctica. Si en TU proyecto ya tienes
// tipos Vehiculo e Incidencia con estos campos y métodos en otro .go
// con `package main`, entonces no copies esta parte.
// Si te daba "undefined: Vehiculo", sí que los necesitas aquí.
//

type Vehiculo struct {
	Matricula      string
	Marca          string
	Modelo         string
	TiempoAtencion int
	incidencia     *Incidencia
}

type Incidencia struct {
	IDIncidencia int
	Tipo         string
	Prioridad    string
	Descripcion  string
	Estado       string
}

func (v *Vehiculo) SetIncidencia(inc *Incidencia) { v.incidencia = inc }
func (v *Vehiculo) GetIncidencia() *Incidencia    { return v.incidencia }

//
// === Estructuras y helpers de simulación ===
//

// ResultadoSimulacion guarda los datos agregados de cada escenario
type ResultadoSimulacion struct {
	Nombre       string
	NumCoches    int
	NumMecMec    int
	NumMecElec   int
	NumMecCarr   int
	DuracionReal time.Duration // tiempo de reloj
	TiempoMedio  float64       // segundos “simulados” por coche
}

// workerTipo representa un mecánico de un tipo concreto
//   - segundos: cuánto tarda en “atender” un coche en segundos simulados
//   - unidad: factor de escala entre tiempo real y tiempo simulado
func workerTipo(segundos int, unidad time.Duration, ch <-chan *Vehiculo, done chan<- *Vehiculo) {
	for v := range ch {
		time.Sleep(time.Duration(segundos) * unidad)
		v.TiempoAtencion += segundos
		done <- v
	}
}

// ejecutarSimulacionEscenario monta un escenario completo con goroutines y canales,
// sin usar tu estructura Taller (es un simulador paralelo, solo para los tests).
func ejecutarSimulacionEscenario(
	nombre string,
	vehiculos []*Vehiculo,
	numMecMec, numMecElec, numMecCarr int,
) ResultadoSimulacion {

	// Escala: 100 ms de reloj = 1 s de taller
	unidad := 100 * time.Millisecond

	// Canales para cada tipo de incidencia
	chMec := make(chan *Vehiculo, len(vehiculos)*2)
	chElec := make(chan *Vehiculo, len(vehiculos)*2)
	chCarr := make(chan *Vehiculo, len(vehiculos)*2)
	done := make(chan *Vehiculo, len(vehiculos)*2)

	// Lanzamos workers (mecánicos) por tipo
	for i := 0; i < numMecMec; i++ {
		go workerTipo(5, unidad, chMec, done) // mecánica
	}
	for i := 0; i < numMecElec; i++ {
		go workerTipo(7, unidad, chElec, done) // eléctrica
	}
	for i := 0; i < numMecCarr; i++ {
		go workerTipo(11, unidad, chCarr, done) // carrocería
	}

	// Encolamos los coches según el tipo de incidencia
	for _, v := range vehiculos {
		inc := v.GetIncidencia()
		if inc == nil {
			continue
		}
		tipo := strings.ToLower(strings.TrimSpace(inc.Tipo))
		switch tipo {
		case "mecanica", "mecánica":
			chMec <- v
		case "electrica", "eléctrica":
			chElec <- v
		case "carroceria", "carrocería":
			chCarr <- v
		default:
			fmt.Println("⚠ Incidencia desconocida:", inc.Tipo)
		}
	}

	total := len(vehiculos)
	atendidos := 0
	inicio := time.Now()

	// Esperamos a que todos los coches se atiendan UNA VEZ
	for atendidos < total {
		<-done
		atendidos++
	}

	duracion := time.Since(inicio)

	// Cerramos canales (los workers terminarán cuando se agoten los datos)
	close(chMec)
	close(chElec)
	close(chCarr)
	close(done)

	// Calculamos el tiempo medio simulado por coche
	suma := 0
	for _, v := range vehiculos {
		suma += v.TiempoAtencion
	}
	media := float64(suma) / float64(total)

	return ResultadoSimulacion{
		Nombre:       nombre,
		NumCoches:    total,
		NumMecMec:    numMecMec,
		NumMecElec:   numMecElec,
		NumMecCarr   : numMecCarr,
		DuracionReal: duracion,
		TiempoMedio:  media,
	}
}

// crearVehiculosTipoUnico crea N coches todos con el mismo tipo de incidencia
func crearVehiculosTipoUnico(numCoches int, tipo string) []*Vehiculo {
	var vs []*Vehiculo
	for i := 0; i < numCoches; i++ {
		v := &Vehiculo{
			Matricula: fmt.Sprintf("%s-%02d", strings.ToUpper(tipo[:1]), i+1),
			Marca:     "Test",
			Modelo:    "Sim",
		}
		v.SetIncidencia(&Incidencia{
			IDIncidencia: i + 1,
			Tipo:         tipo,
			Prioridad:    "media",
			Descripcion:  "simulada",
			Estado:       "abierta",
		})
		vs = append(vs, v)
	}
	return vs
}

// crearVehiculosMixtos crea coches alternando mecánica/eléctrica/carrocería
func crearVehiculosMixtos(numCoches int) []*Vehiculo {
	tipos := []string{"mecanica", "electrica", "carroceria"}
	var vs []*Vehiculo
	for i := 0; i < numCoches; i++ {
		tipo := tipos[i%3]
		v := &Vehiculo{
			Matricula: fmt.Sprintf("MIX-%02d", i+1),
			Marca:     "Test",
			Modelo:    "Mix",
		}
		v.SetIncidencia(&Incidencia{
			IDIncidencia: i + 1,
			Tipo:         tipo,
			Prioridad:    "media",
			Descripcion:  "simulada",
			Estado:       "abierta",
		})
		vs = append(vs, v)
	}
	return vs
}

// =======================
// TEST PRINCIPAL
// =======================

func TestEscenariosTaller(t *testing.T) {
	fmt.Println("====================================")
	fmt.Println("     ESCENARIOS DE SIMULACIÓN       ")
	fmt.Println("====================================")

	n := 15 // nº base de coches

	// A) Duplicar nº de coches con misma plantilla de mecánicos
	resA1 := ejecutarSimulacionEscenario(
		"A1: N coches (MEC)",
		crearVehiculosTipoUnico(n, "mecanica"),
		3, 0, 0,
	)
	resA2 := ejecutarSimulacionEscenario(
		"A2: 2N coches (MEC)",
		crearVehiculosTipoUnico(2*n, "mecanica"),
		3, 0, 0,
	)

	// B) Misma carga, distinta plantilla (1-1-1 vs 2-2-2)
	mixB1 := crearVehiculosMixtos(50)
	mixB2 := crearVehiculosMixtos(50)
	resB1 := ejecutarSimulacionEscenario("B1: plantilla 1-1-1", mixB1, 1, 1, 1)
	resB2 := ejecutarSimulacionEscenario("B2: plantilla 2-2-2", mixB2, 2, 2, 2)

	// C) Misma plantilla total (5 mecánicos), distinta distribución de especialidad
	mixC1 := crearVehiculosMixtos(50)
	mixC2 := crearVehiculosMixtos(50)
	resC1 := ejecutarSimulacionEscenario("C1: 3M/1E/1C (5 mec)", mixC1, 3, 1, 1)
	resC2 := ejecutarSimulacionEscenario("C2: 1M/3E/3C (7 mec)", mixC2, 1, 3, 3)

	fmt.Println("\nRESULTADOS (tiempo medio en “segundos de taller”):")
	printResultado(resA1)
	printResultado(resA2)
	printResultado(resB1)
	printResultado(resB2)
	printResultado(resC1)
	printResultado(resC2)
}

func printResultado(r ResultadoSimulacion) {
	fmt.Printf(
		"- %-24s | Coches:%2d | Mec(M/E/C): %d/%d/%d | Duración real: %6.2f s | Tmedio: %.2f s\n",
		r.Nombre,
		r.NumCoches,
		r.NumMecMec, r.NumMecElec, r.NumMecCarr,
		r.DuracionReal.Seconds(),
		r.TiempoMedio,
	)
}

// =======================
// BENCHMARKS
// =======================

func BenchmarkEscenarioA(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ejecutarSimulacionEscenario("A1",
			crearVehiculosTipoUnico(10, "mecanica"), 3, 0, 0)
		ejecutarSimulacionEscenario("A2",
			crearVehiculosTipoUnico(20, "mecanica"), 3, 0, 0)
	}
}

func BenchmarkEscenarioB(b *testing.B) {
	for i := 0; i < b.N; i++ {
		v1 := crearVehiculosMixtos(30)
		v2 := crearVehiculosMixtos(30)
		ejecutarSimulacionEscenario("B1", v1, 1, 1, 1)
		ejecutarSimulacionEscenario("B2", v2, 2, 2, 2)
	}
}

func BenchmarkEscenarioC(b *testing.B) {
	for i := 0; i < b.N; i++ {
		v1 := crearVehiculosMixtos(30)
		v2 := crearVehiculosMixtos(30)
		ejecutarSimulacionEscenario("C1", v1, 3, 1, 1)
		ejecutarSimulacionEscenario("C2", v2, 1, 3, 3)
	}
}
