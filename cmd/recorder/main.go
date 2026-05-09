// Package main is the entrypoint for vrefiq-recorder, the systemd service that
// captures Stratux GDL90 broadcasts and auto-uploads finished flights to VrefIQ.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const version = "0.1.0"

func main() {
	log.Printf("vrefiq-recorder %s starting", version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("shutdown requested")
		cancel()
	}()

	// TODO: wire gdl90 listener -> flightdetect -> file writer -> uploader.
	<-ctx.Done()
	log.Println("vrefiq-recorder stopped")
}
