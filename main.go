package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/codyconfer/pockit/cmd"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cmd.RunWithInput(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	cancel()
	os.Exit(code)
}
