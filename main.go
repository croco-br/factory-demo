// factory-demo: small HTTP service the Software Factory implements against.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/croco-br/factory-demo/internal/store"
)

func main() {
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           routes(store.New()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server exited", "err", err)
		os.Exit(1)
	}
}
