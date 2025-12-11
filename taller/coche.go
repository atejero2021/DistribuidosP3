package main

import (
	"math/rand"
)

func CrearCoches(config ConfigTaller) []*Coche {
	coches := make([]*Coche, 0)
	idCoche := 1

	// Coches categoría A (Mecánica - Prioridad Alta - 5 segundos)
	for i := 0; i < config.CochesA; i++ {
		coches = append(coches, &Coche{
			ID:         idCoche,
			Incidencia: Mecanica,
			Prioridad:  Alta,
			Tiempo:     5,

		})
		idCoche++
	}

	// Coches categoría B (Eléctrica - Prioridad Media - 3 segundos)
	for i := 0; i < config.CochesB; i++ {
		coches = append(coches, &Coche{
			ID:         idCoche,
			Incidencia: Electrica,
			Prioridad:  Media,
			Tiempo:     3,

		})
		idCoche++
	}

	// Crear coches categoría C (Carrocería - Prioridad Baja - 1 segundo)
	for i := 0; i < config.CochesC; i++ {
		coches = append(coches, &Coche{
			ID:         idCoche,
			Incidencia: Carroceria,
			Prioridad:  Baja,
			Tiempo:     1,
		})
		idCoche++
	}

	// Mezclar aleatoriamente los coches
	rand.Shuffle(len(coches), func(i, j int) {
		coches[i], coches[j] = coches[j], coches[i]
	})

	return coches
}
