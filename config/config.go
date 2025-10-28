package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort   string
	SolanaRPCURL string
	RedisURL     string
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort:   getEnv("SERVER_PORT", "8081"),
		SolanaRPCURL: getEnv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com"),
		RedisURL:     getEnv("REDIS_URL", "redis://localhost:6379"),
	}

	log.Printf("✅ Config loaded: RPC=%s, Port=%s", cfg.SolanaRPCURL, cfg.ServerPort)
	return cfg
}

func getEnv(key, def string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return def
}
