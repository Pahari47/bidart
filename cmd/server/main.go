package main

import (
	"fmt"

	"github.com/pahari47/bidart/internal/config"
	"github.com/pahari47/bidart/internal/router"
)

// entry point of the server
func main() {
	cfg := config.LoadConfig()
	r := router.SetupRouter()
	fmt.Println("running server on port", cfg.Port)

	r.Run(":" + cfg.Port)
}