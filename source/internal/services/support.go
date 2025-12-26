package services

import (
	"time"
)

// RealClock implements domain.Clock using time.Now.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

// NanoIDGenerator is a simple timestamp-based generator.
type NanoIDGenerator struct{}

func (NanoIDGenerator) NewID(prefix string) string {
	return prefix + "-" + time.Now().UTC().Format("20060102T150405.000000000")
}
