// Command server serves one detective case as a JSON API and the browser game.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
	"github.com/Zmey56/hallucination-detective/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	caseName := flag.String("case", "lost-shell.json", "embedded case file to serve")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(listenAddr(*addr, os.Getenv("PORT")), *caseName, log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

// listenAddr returns the address to listen on. A PORT environment variable,
// as set by Cloud Run and similar hosts, wins over the -addr flag.
func listenAddr(flagAddr, port string) string {
	if port != "" {
		return ":" + port
	}
	return flagAddr
}

func run(addr, caseName string, log *slog.Logger) error {
	c, err := detective.Load(cases.FS, caseName)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           server.New(c),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr, "case", c.ID)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
