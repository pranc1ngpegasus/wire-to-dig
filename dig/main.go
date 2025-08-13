package main

import (
	"net/http"

	"go.uber.org/dig"
)

func main() {
	c := dig.New()
	if err := c.Provide(NewHandler); err != nil {
		panic(err)
	}

	if err := c.Provide(NewServer); err != nil {
		panic(err)
	}

	if err := c.Invoke(func(server *http.Server) error {
		return server.ListenAndServe()
	}); err != nil {
		panic(err)
	}
}
