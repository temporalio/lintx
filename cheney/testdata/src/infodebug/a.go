package infodebug

import (
	"log"

	"go.uber.org/zap"
)

type Logger interface {
	Warn(string)
	Warningf(string, ...any)
	Info(string)
}

func f(z *zap.Logger, l Logger) {
	log.Println("x")
	_ = log.Flags()
	log.Fatalf("x")  // want "log level fatal; log at Info or Debug and handle the problem instead"
	log.Panicln("x") // want "log level panic"
	z.Error("x")     // want "log level error"
	z.DPanic("x")    // want "log level dpanic"
	z.Info("x")
	z.Debug("x")
	l.Warn("x")     // want "log level warn"
	l.Warningf("x") // want "log level warning"
	l.Info("x")
}
