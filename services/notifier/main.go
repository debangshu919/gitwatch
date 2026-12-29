// Command notifier is the GitWatch notification delivery process.
package main

import (
	"fmt"
	"os"

	"github.com/debangshu919/gitwatch/internal/boot"
	"github.com/debangshu919/gitwatch/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "notifier: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	rt := boot.New("notifier")
	ctx, stop := boot.NotifyContext()
	defer stop()

	addr := config.Get("NOTIFIER_ADDR", ":8082")
	rt.Log.Info("starting notifier bootstrap")
	return boot.ServeHTTP(ctx, rt.Log, addr, boot.HealthMux())
}
