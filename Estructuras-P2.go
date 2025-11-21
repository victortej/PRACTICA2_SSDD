package main

import (
	"fmt"
	"sync"
	"time"
)

//////////////////////////////////////////////////////
//  CONSTANTES DE TIEMPOS (SIMULAN EL TRABAJO REAL)
//////////////////////////////////////////////////////

const (
	TiempoMecanica   = 5 * time.Second
	TiempoElectrica  = 7 * time.Second
	TiempoCarroceria = 11 * time.Second

	// Si un coche acumula más de esto → PRIORIDAD
	UmbralPrioridad = 15 * time.Second
)

//////////////////////////////////////////////////////
//  ESTRUCTURAS DE DATOS
//////////////////////////////////////////////////////

// Petición de atención
type SolicitudAtencion struct {
	Matricula      string
	TipoIncidencia string
}

// Información de cada mecánico
type Mecanico struct {
	ID           int
	Especialidad string
	Activo       bool
}

// Mensaje enviado desde un mecánico al gestor central
type Notificacion struct {
	Matricula       string
	TipoIncidencia  string
	MecanicoID      int
	TiempoTrabajado time.Duration
	Estado          string // "CERRADA" o "CONTINUA"
}

// Control seguro de tiempos totales por coche
type EstadoGlobalVehiculos struct {
	Tiempos sync.Map // clave: matricula, valor: time.Duration
}

func NuevoEstadoGlobal() *EstadoGlobalVehiculos {
	return &EstadoGlobalVehiculos{}
}

func (e *EstadoGlobalVehiculos) SumarTiempo(mat string, t time.Duration) time.Duration {
	actual, _ := e.Tiempos.Load(mat)
	if actual != nil {
		t += actual.(time.Duration)
	}
	e.Tiempos.Store(mat, t)
	return t
}

func (e *EstadoGlobalVehiculos) Eliminar(mat string) {
	e.Tiempos.Delete(mat)
}

func (e *EstadoGlobalVehiculos) Mostrar() {
	fmt.Println("---- RESULTADOS POR VEHÍCULO ----")
	e.Tiempos.Range(func(k, v interface{}) bool {
		fmt.Printf("  %s → %v\n", k, v)
		return true
	})
	return
}

//////////////////////////////////////////////////////
//  ESTRUCTURA PRINCIPAL DEL TALLER
//////////////////////////////////////////////////////

type Taller struct {
	// Concurrencia
	Mecanicos sync.Map
	NextID    int
	MutexID   sync.Mutex

	// Canales principales
	ColaLlegadas    chan SolicitudAtencion
	TareasMecanica  chan SolicitudAtencion
	TareasElectrica chan SolicitudAtencion
	TareasCarroceria chan SolicitudAtencion
	Notificaciones  chan Notificacion

	// Gestión
	Tiempos      *EstadoGlobalVehiculos
	wg           sync.WaitGroup
	CochesTotales int
}
