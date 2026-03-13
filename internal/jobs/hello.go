package jobs

import (
	"fmt"
	"time"
)

// HelloJob contiene la lógica que queremos ejecutar.
func HelloJob() {
	// NOTA TÉCNICA: Usamos fmt.Println porque pediste imprimir en local.
	// RECUERDA: En producción ESTO ES UN ERROR. Debes inyectar un logger estructurado (slog o zap).
	fmt.Printf("[%s] Hola mundo\n", time.Now().Format(time.RFC3339))
}