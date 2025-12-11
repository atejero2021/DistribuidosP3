package main

import (
	"math/rand"
	"testing"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// Ejecuta la simulacion, se llamara en cada test
func ejecutarTest(t *testing.T, nombreTest string, metodo string, config ConfigTaller) {
	coches := CrearCoches(config)
	logger := NewLogger()

	var duracion time.Duration

	if metodo == "Mutex" {
		taller := NewTallerMutex(config.NumPlazas, config.NumMecanicos, logger)
		duracion = taller.Simular(coches)
	} else {
		taller := NewTallerChannel(config.NumPlazas, config.NumMecanicos, logger)
		duracion = taller.Simular(coches)
	}

	t.Logf("Resultado %s - %s: %.2f segundos", nombreTest, metodo, duracion.Seconds())
}

// TEST 1: (10A, 10B, 10C)

func Test1_Mutex(t *testing.T) {
	config := ConfigTaller{NumPlazas: 5, NumMecanicos: 3, CochesA: 10, CochesB: 10, CochesC: 10}
	ejecutarTest(t, "Test 1", "Mutex", config)
}

func Test1_WaitGroup(t *testing.T) {
	config := ConfigTaller{NumPlazas: 5, NumMecanicos: 3, CochesA: 10, CochesB: 10, CochesC: 10}
	ejecutarTest(t, "Test 1", "Channel", config)
}

// TEST 2: (20A, 5B, 5C)

func Test2_Mutex(t *testing.T) {
	config := ConfigTaller{NumPlazas: 5, NumMecanicos: 3, CochesA: 20, CochesB: 5, CochesC: 5}
	ejecutarTest(t, "Test 2", "Mutex", config)
}

func Test2_WaitGroup(t *testing.T) {
	config := ConfigTaller{NumPlazas: 5, NumMecanicos: 3, CochesA: 20, CochesB: 5, CochesC: 5}
	ejecutarTest(t, "Test 2", "Channel", config)
}

// TEST 3: (5A, 5B, 20C)

func Test3_Mutex(t *testing.T) {
	config := ConfigTaller{NumPlazas: 5, NumMecanicos: 3, CochesA: 5, CochesB: 5, CochesC: 20}
	ejecutarTest(t, "Test 3", "Mutex", config)
}

func Test3_WaitGroup(t *testing.T) {
	config := ConfigTaller{NumPlazas: 5, NumMecanicos: 3, CochesA: 5, CochesB: 5, CochesC: 20}
	ejecutarTest(t, "Test 3", "Channel", config)
}