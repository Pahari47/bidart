package main

import (
	"fmt"

	"github.com/pahari47/bidart/internal/config"
)

// entry point of the server
func main() {
	cfg := config.LoadConfig()
	fmt.Println("running server on port", cfg.Port)
}