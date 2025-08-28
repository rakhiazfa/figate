package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func LoadEnv() error {
	if err := godotenv.Load(); err != nil {
		return err
	}

	return nil
}

func Get(key string, fb ...string) string {
	value := os.Getenv(key)

	if len(fb) > 0 && value == "" {
		return fb[0]
	}

	return value
}

func GetInt(key string, fb ...int) int {
	value := Get(key)

	if len(fb) > 0 && value == "" {
		return fb[0]
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		log.Panicf("failed to convert string to int : %+v", err)
	}

	return intValue
}

func GetDuration(key string, fb ...time.Duration) time.Duration {
	value := Get(key)

	if len(fb) > 0 && value == "" {
		return fb[0]
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		log.Panicf("failed to convert string to int : %+v", err)
	}

	return time.Duration(intValue)
}

func GetBool(key string, fb ...bool) bool {
	value := Get(key)

	if len(fb) > 0 && value == "" {
		return fb[0]
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		log.Panicf("failed to convert string to bool : %+v", err)
	}

	return boolValue
}
