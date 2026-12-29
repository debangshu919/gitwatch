// Command poller is the GitWatch GitHub polling process.
package main

import (
	"fmt"
	"os"

	"github.com/debangshu919/gitwatch/internal/boot"
	"github.com/debangshu919/gitwatch/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "poller: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	rt := boot.New("poller")
	ctx, stop := boot.NotifyContext()
	defer stop()

	addr := config.Get("POLLER_ADDR", ":8081")
	rt.Log.Info("starting poller bootstrap")
	return boot.ServeHTTP(ctx, rt.Log, addr, boot.HealthMux())
}
