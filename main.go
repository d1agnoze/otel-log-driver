package main

import "github.com/d1agnoze/oteldriver/driver"

func main() {
	server := driver.NewHttpServer(":8080")

	if err := server.Start(); err != nil {
		panic(err)
	}
}
