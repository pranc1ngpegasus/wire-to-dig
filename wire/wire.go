//go:build wireinject
// +build wireinject

package main

import (
	"net/http"

	"github.com/google/wire"
)

type app struct {
	server *http.Server
}

func initialize() (*app, error) {
	wire.Build(
		NewHandler,
		NewServer,

		wire.Struct(new(app), "*"),
	)

	return nil, nil
}
