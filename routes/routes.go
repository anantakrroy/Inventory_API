package routes

import (
	"net/http"

	"inventory_management/handlers"
	"inventory_management/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, handler *handlers.InventoryHandler) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "OK",
			"message": "Inventory API running",
		})
	})

	inventory := router.Group("/inventory")
    inventory.Use(middleware.RateLimitMiddleware())
	inventory.GET("", handler.GetAllItems)
	inventory.GET("/:id", handler.GetItemByID)
	inventory.POST("", handler.CreateItem)
	inventory.PUT("/:id", handler.UpdateItem)
	inventory.DELETE("/:id", handler.DeleteItem)
}
