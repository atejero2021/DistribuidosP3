package main

import (
	"sync"
	"time"
)

// Usando channels y WaitGroup con Gestor de Prioridad
type TallerChannel struct {
	numPlazas      int
	numMecanicos   int
	logger         *Logger
	
	gestorPlazas    *GestorPrioridad
	gestorMecanicos *GestorPrioridad
	gestorLimpieza  *GestorPrioridad
	gestorRevision  *GestorPrioridad
}

func NewTallerChannel(numPlazas, numMecanicos int, logger *Logger) *TallerChannel {
	return &TallerChannel{
		numPlazas:    numPlazas,
		numMecanicos: numMecanicos,
		logger:       logger,
		
		// Inicializamos los gestores con su capacidad
		gestorPlazas:    NewGestorPrioridad(numPlazas),
		gestorMecanicos: NewGestorPrioridad(numMecanicos),
		gestorLimpieza:  NewGestorPrioridad(1),
		gestorRevision:  NewGestorPrioridad(1),
	}
}

func (t *TallerChannel) faseDocumentacion(coche *Coche) {
	// 1. Pedir plaza (esperará aquí si está lleno, respetando prioridad)
	t.gestorPlazas.Entrar(coche)
	
	t.logger.Log(coche, FaseLlegada, Entrando)
	
	// Añadimos tiempo aleatorio
	SleepConVariacion(coche.Tiempo)
	t.logger.Log(coche, FaseLlegada, Saliendo)
}

func (t *TallerChannel) faseReparacion(coche *Coche) {
	// 2. Pedir mecánico
	t.gestorMecanicos.Entrar(coche)
	
	t.logger.Log(coche, FaseReparacion, Entrando)
	
	// Añadimos tiempo aleatorio
	SleepConVariacion(coche.Tiempo)
	t.logger.Log(coche, FaseReparacion, Saliendo)
	
	// Liberar mecánico
	t.gestorMecanicos.Salir()
	
}

func (t *TallerChannel) faseLimpieza(coche *Coche) {
	// 3. Pedir zona limpieza
	t.gestorLimpieza.Entrar(coche)
	
	t.logger.Log(coche, FaseLimpieza, Entrando)
	
	// Añadimos tiempo aleatorio
	SleepConVariacion(coche.Tiempo)
	t.logger.Log(coche, FaseLimpieza, Saliendo)
	
	// Liberar zona limpieza
	t.gestorLimpieza.Salir()
}

func (t *TallerChannel) faseRevision(coche *Coche) {
	// 4. Pedir zona revisión
	t.gestorRevision.Entrar(coche)
	
	t.logger.Log(coche, FaseRevision, Entrando)
	
	// Añadimos tiempo aleatorio
	SleepConVariacion(coche.Tiempo)
	t.logger.Log(coche, FaseRevision, Saliendo)
	
	// Liberar zona revisión
	t.gestorRevision.Salir()
	
	// Liberar plaza al terminar la revision
	t.gestorPlazas.Salir()
}

func (t *TallerChannel) ProcesarCoche(coche *Coche, wg *sync.WaitGroup) {
	defer wg.Done()
	
	t.faseDocumentacion(coche)
	t.faseReparacion(coche)
	t.faseLimpieza(coche)	
	t.faseRevision(coche)
}

func (t *TallerChannel) Simular(coches []*Coche) time.Duration {
	inicio := time.Now()
	
	var wg sync.WaitGroup
	
	cochesPorPrioridad := ordenarPorPrioridad(coches)
	
	for _, coche := range cochesPorPrioridad {
		wg.Add(1)
		go t.ProcesarCoche(coche, &wg)
		// Pequeño delay para que no lleguen a la vez
		time.Sleep(10 * time.Millisecond) 
	}
	
	wg.Wait()
	return time.Since(inicio)
}