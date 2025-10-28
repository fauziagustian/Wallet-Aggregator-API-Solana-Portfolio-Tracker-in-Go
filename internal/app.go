package internal

import (
	"log"
	"wallet-service/config"
	"wallet-service/internal/api"
)

func RunApp() {
	cfg := config.LoadConfig()

	router := api.SetupRouter(cfg)

	addr := ":" + cfg.ServerPort
	log.Printf("🚀 Wallet Service running on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
