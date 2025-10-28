# 🪙 Wallet Service (DeBank-like Solana Portfolio Aggregator)

> A modern **Go microservice** to fetch and aggregate Solana (Phantom) wallet data — designed with **clean architecture** and **concurrent RPC calls** for high performance, similar to how [DeBank](https://debank.com/) tracks multi-chain portfolios.

---

## 🚀 Overview

This project is a backend microservice built with **Golang + Gin**, designed to:
- Fetch **real-time Solana wallet portfolio** (SOL + SPL tokens)
- Perform **parallel RPC calls** using **goroutines**
- Provide a clean and modular architecture for scalability
- Be easily extended with Redis caching, Kafka events, PostgreSQL persistence, or REST APIs

Perfect for learning:
- **Go concurrency**
- **API microservice architecture**
- **Clean modular project layout**

---

## 🧩 Architecture Overview

wallet-service/
│
├── cmd/ # Application entry point
│ └── main.go
│
├── config/ # Configuration & environment setup
│ ├── config.go
│ ├── postgres.go
│ ├── redis.go # (optional / stub if Redis not installed)
│ └── kafka.go
│
├── internal/ # Application core
│ ├── api/ # HTTP layer
│ │ ├── handlers/ # Controllers
│ │ ├── middlewares/ # Auth / logger / tracing
│ │ └── routes.go # Router setup
│ │
│ ├── services/ # Business logic
│ │ ├── wallet_service.go
│ │ └── goroutine_service.go
│ │
│ ├── repository/ # Database access (if needed)
│ ├── models/ # Structs, DTOs, entities
│ ├── redis/ # Caching layer
│ ├── utils/ # Helper & response utilities
│ └── app.go # Initialize dependencies & server
│
├── pkg/ # Shared utilities or constants
│ └── constants/
│ └── topics.go
│
├── .env # Environment variables
├── go.mod
├── go.sum
└── README.md


# Wallet-Aggregator-API-Solana-Portfolio-Tracker-in-Go
