package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/luism2302/chess-server/internal/game"
)

type application struct {
	game   *game.Game
	srv    *http.Server
	logger *slog.Logger
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	port := ":8080"

	game, err := game.New("")
	if err != nil {
		logger.Error("couldn't start game")
		os.Exit(1)
	}

	app := &application{
		game:   game,
		logger: logger,
	}
	app.srv = &http.Server{
		Addr:    port,
		Handler: app.routes(),
	}

	logger.Info("starting server", slog.String("port", port))
	if err := app.serve(); err != nil {
		logger.Error("error during execution", slog.String("err", err.Error()))
		os.Exit(1)
	}
}

func (app *application) serve() error {
	return app.srv.ListenAndServe()
}
