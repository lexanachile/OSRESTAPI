package config

import (
	"os"
	"time"
)

const (
	DBConnectRetryCount = 5
	DBConnectRetrySleep = 2 * time.Second
	CacheTTL            = 10 * time.Minute
	CircuitBreakerSleep = 10 * time.Second
	MaxFailures         = 3
)

func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
