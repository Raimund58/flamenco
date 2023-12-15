package process

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog/log"
)

// InstallTerminationHandler spawns a goroutine that monitors for SIGINT and SIGTERM and calls terminationHandler
func InstallTerminationHandler(terminatonHandler func()) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	signal.Notify(signals, syscall.SIGTERM)
	go func() {
		for signum := range signals {
			log.Info().Str("signal", signum.String()).Msg("termination request received, shutting down")
			terminatonHandler()
		}
	}()
}
