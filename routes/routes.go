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
	router.GET("", handler.GetAllItems)
	router.GET("/:id", handler.GetItemByID)
	router.POST("", handler.CreateItem)
	router.PUT("/:id", handler.UpdateItem)
	router.DELETE("/:id", handler.DeleteItem)
}
