package main

import (
	"fmt"

	"Gold-start/internal/server"
)

func main() {

	srv := server.NewServer()

	fmt.Println("Server running on port 8080")

	err := srv.Start(":8080")
	if err != nil {
		panic(err)
	}
}
