package main

import (
	"sort"
	"sync"
	"time"
)

// TallerMutex implementa el taller usando el patrón Monitor (RWMutex + Cond)
type TallerMutex struct {
	numPlazas       int
	numMecanicos    int
	
	// Contadores de recursos disponibles
	plazasLibres    int
	mecanicosLibres int
	
	// Recursos exclusivos (capacidad 1) para fases finales
	limpiezaLibre   bool
	revisionLibre   bool

	logger          *Logger
	
	// Uso de RWMutex
	mu   sync.RWMutex
	cond *sync.Cond
	
	// Colas de espera para gestionar prioridad estricta
	colaPlazas    []*Coche
	colaMecanicos []*Coche
	colaLimpieza  []*Coche
	colaRevision  []*Coche
}

func NewTallerMutex(numPlazas, numMecanicos int, logger *Logger) *TallerMutex {
	t := &TallerMutex{
		
		// Al inicio plazas y mecanicos libres
		numPlazas:       numPlazas,
		numMecanicos:    numMecanicos,
		plazasLibres:    numPlazas,     
		mecanicosLibres: numMecanicos,  
		limpiezaLibre:   true,          
		revisionLibre:   true,          
		logger:          logger,
		colaPlazas:      make([]*Coche, 0),
		colaMecanicos:   make([]*Coche, 0),
		colaLimpieza:    make([]*Coche, 0),
		colaRevision:    make([]*Coche, 0),
	}

	t.cond = sync.NewCond(&t.mu)
	return t
}

func (t *TallerMutex) ordenarCola(cola []*Coche) {
	sort.Slice(cola, func(i, j int) bool {
		
		// Orden de prioridad
		if cola[i].Prioridad != cola[j].Prioridad {
			return cola[i].Prioridad < cola[j].Prioridad
		}
		// FIFO si tienen la misma prioridad (desempate por ID)
		return cola[i].ID < cola[j].ID
	})
}

// FASE 1: Llegada y Documentación
func (t *TallerMutex) faseDocumentacion(coche *Coche) {
	t.mu.Lock()
	
	// Añadirse a la cola de plazas
	t.colaPlazas = append(t.colaPlazas, coche)
	t.ordenarCola(t.colaPlazas) 
	
	// Esperar mientras: NO haya plazas O yo NO sea el primero de la cola
	for t.plazasLibres == 0 || t.colaPlazas[0].ID != coche.ID {
		t.cond.Wait()
	}
	
	// 3. Ocupar recurso
	t.colaPlazas = t.colaPlazas[1:] 
	t.plazasLibres--
	
	t.mu.Unlock()

	// Simulación de trabajo (fuera de la sección crítica)
	t.logger.Log(coche, FaseLlegada, Entrando)
	
	SleepConVariacion(coche.Tiempo)
	t.logger.Log(coche, FaseLlegada, Saliendo)
}

// FASE 2: Reparación Mecánica
func (t *TallerMutex) faseReparacion(coche *Coche) {
	t.mu.Lock()
	
	// Añadirse a la cola de mecánicos
	t.colaMecanicos = append(t.colaMecanicos, coche)
	t.ordenarCola(t.colaMecanicos)

	// Esperar mecánico y turno
	for t.mecanicosLibres == 0 || t.colaMecanicos[0].ID != coche.ID {
		t.cond.Wait()
	}

	// Ocupar mecánico
	t.colaMecanicos = t.colaMecanicos[1:]
	t.mecanicosLibres--
	
	t.mu.Unlock()
	
	// Trabajo de reparación
	t.logger.Log(coche, FaseReparacion, Entrando)
	
	SleepConVariacion(coche.Tiempo)
	
	t.logger.Log(coche, FaseReparacion, Saliendo)
	
	// Al salir de reparación, libero el MECÁNICO, pero NO la plaza (sigue dentro del taller)
	t.mu.Lock()
	t.mecanicosLibres++ 
	t.cond.Broadcast()
	t.mu.Unlock()
}

// FASE 3: Limpieza
func (t *TallerMutex) faseLimpieza(coche *Coche) {
	t.mu.Lock()
	
	t.colaLimpieza = append(t.colaLimpieza, coche)
	t.ordenarCola(t.colaLimpieza)

	for !t.limpiezaLibre || t.colaLimpieza[0].ID != coche.ID {
		t.cond.Wait()
	}

	t.colaLimpieza = t.colaLimpieza[1:]
	t.limpiezaLibre = false
	t.mu.Unlock()

	t.logger.Log(coche, FaseLimpieza, Entrando)
	
	SleepConVariacion(coche.Tiempo)
	
	t.logger.Log(coche, FaseLimpieza, Saliendo)

	t.mu.Lock()
	t.limpiezaLibre = true
	t.cond.Broadcast()
	t.mu.Unlock()
}

// FASE 4: Revisión Final y Salida
func (t *TallerMutex) faseRevision(coche *Coche) {
	t.mu.Lock()
	
	t.colaRevision = append(t.colaRevision, coche)
	t.ordenarCola(t.colaRevision)

	for !t.revisionLibre || t.colaRevision[0].ID != coche.ID {
		t.cond.Wait()
	}

	t.colaRevision = t.colaRevision[1:]
	t.revisionLibre = false
	t.mu.Unlock()

	t.logger.Log(coche, FaseRevision, Entrando)
	
	SleepConVariacion(coche.Tiempo)
	
	t.logger.Log(coche, FaseRevision, Saliendo)

	// FIN DEL PROCESO: Liberar todo.
	t.mu.Lock()
	t.revisionLibre = true 
	t.plazasLibres++       
	t.cond.Broadcast()     
	t.mu.Unlock()
}

func (t *TallerMutex) ProcesarCoche(coche *Coche, wg *sync.WaitGroup) {
	defer wg.Done()
	
	t.faseDocumentacion(coche)
	t.faseReparacion(coche)
	t.faseLimpieza(coche)
	t.faseRevision(coche)
}

func (t *TallerMutex) Simular(coches []*Coche) time.Duration {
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