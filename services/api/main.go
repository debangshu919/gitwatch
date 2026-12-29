// Command api is the GitWatch HTTP API process.
package main

import (
	"fmt"
	"os"

	"github.com/debangshu919/gitwatch/internal/boot"
	"github.com/debangshu919/gitwatch/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "api: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	rt := boot.New("api")
	ctx, stop := boot.NotifyContext()
	defer stop()

	addr := config.Get("API_ADDR", ":8080")
	rt.Log.Info("starting api bootstrap")
	return boot.ServeHTTP(ctx, rt.Log, addr, boot.HealthMux())
}
