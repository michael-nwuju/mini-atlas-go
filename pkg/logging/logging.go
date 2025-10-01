package logging

import (
	"log"
	"os"
)

// Logger is a thin wrapper around the standard library logger.
// TODO: Replace with structured logging (zap/logrus) as the project evolves.
var Logger = log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
