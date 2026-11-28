package env

import (
	"os"
	"strconv"
)

func GetString(key string, fallback ...string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}

	if len(fallback) > 0 {
		return fallback[0]
	}

	return ""
}

func GetInt(key string, fallback ...int) int {
	defaultVal := 0

	if len(fallback) > 0 {
		defaultVal = fallback[0]
	}

	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultVal
	}

	parsedVal, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}

	return parsedVal
}
