package services

import "log"

type StdLogger struct{}

func (StdLogger) Infof(msg string, args ...any)  { log.Printf(msg, args...) }
func (StdLogger) Errorf(msg string, args ...any) { log.Printf(msg, args...) }
