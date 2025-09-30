package main

import (
	"os"

	"github.com/d1agnoze/oteldriver/driver"
)

func main() {
	addr := os.Getenv("PORT")
	if addr == "" {
		panic("web port environment variable is required")
	}

	server := driver.NewHttpServer(":" + addr)

	if err := server.Start(); err != nil {
		panic(err)
	}
}
