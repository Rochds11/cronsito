package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/robfig/cron/v3"
	
	// Importamos tu paquete interno
	"cronsito/internal/jobs" 
)

func main() {
	// 1. Instanciar cron. 
	// Error común: usar cron.New() por defecto usa el estándar de 5 campos (minutos).
	// Usamos WithSeconds() para habilitar 6 campos y poder probar rápido en local.
	c := cron.New(cron.WithSeconds())

	// 2. Programar el Job. La expresión "*/5 * * * * *" significa "cada 5 segundos".
	// Pasamos la referencia de la función jobs.HelloJob, NO la ejecutamos con ().
	_, err := c.AddFunc("*/5 * * * * *", jobs.HelloJob)
	if err != nil {
		fmt.Printf("Error fatal al programar el cronjob: %v\n", err)
		os.Exit(1) // Falla rápido si hay error de configuración
	}

	// 3. Iniciar el cron en un goroutine en segundo plano
	c.Start()
	fmt.Println("✅ Cron iniciado. Imprimiendo cada 5 segundos. Presiona Ctrl+C para detener.")

	// 4. Graceful Shutdown (El estándar correcto de la comunidad)
	// Capturamos las señales de interrupción del sistema operativo.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	// El hilo principal se bloquea aquí hasta recibir una señal
	<-sigChan

	fmt.Println("\n🛑 Señal recibida. Deteniendo el cron de forma segura...")
	
	// Stop() detiene el scheduler, pero deja que los jobs en curso terminen.
	// Devuelve un context que usamos para esperar.
	ctx := c.Stop()
	<-ctx.Done()
	
	fmt.Println("💀 Proceso finalizado limpiamente.")
}