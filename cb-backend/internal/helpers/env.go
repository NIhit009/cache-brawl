package helpers

import "os"

func GetString(code, fallback string) string {
	val, ok := os.LookupEnv(code)
	if !ok {
		return fallback
	}
	return val
}