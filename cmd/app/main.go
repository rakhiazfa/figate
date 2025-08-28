package main

import (
	"fmt"
	"runtime"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rakhiazfa/figate/internal/wire"
	"github.com/rakhiazfa/figate/pkg/config"
	"github.com/sirupsen/logrus"
)

func main() {
	config.LoadEnv()

	runtime.GOMAXPROCS(config.GetInt("MAX_PROCS", runtime.NumCPU()))

	local, err := time.LoadLocation(config.Get("APP_TIMEZONE", "UTC"))
	if err != nil {
		logrus.Fatalf("Failed to load location: %+v", err)
	}

	time.Local = local

	addr := fmt.Sprintf("%s:%d", config.Get("APP_HOST", "127.0.0.1"), config.GetInt("APP_PORT", 8080))

	err = wire.Bootstrap().Listen(addr, fiber.ListenConfig{
		EnablePrefork: config.GetBool("ENABLE_PREFORK", false),
	})
	if err != nil {
		logrus.Fatalf("Failed to run application: %+v", err)
	}
}
