package handlers

import (
	"net/http"
	"wallet-service/config"
	"wallet-service/internal/services"
	"wallet-service/internal/utils"

	"github.com/gin-gonic/gin"
)

// WalletRequest merepresentasikan JSON body
type WalletRequest struct {
	Address string `json:"address" binding:"required"`
}

// PostWalletPortfolio menerima request JSON body
func PostWalletPortfolio(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req WalletRequest

		// Parse JSON body
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "invalid JSON body or missing 'address'")
			return
		}

		service := services.NewWalletService(cfg.SolanaRPCURL)
		result, err := service.FetchPortfolio(req.Address)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadGateway, err.Error())
			return
		}

		utils.SuccessResponse(c, http.StatusOK, result)
	}
}
