package zap

type Logger struct{}

func (*Logger) Info(string, ...any)   {}
func (*Logger) Debug(string, ...any)  {}
func (*Logger) Error(string, ...any)  {}
func (*Logger) DPanic(string, ...any) {}
