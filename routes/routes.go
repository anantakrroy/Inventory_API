package routes

import (
	"net/http"

	"inventory_management/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, handler *handlers.InventoryHandler) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "OK",
			"message": "Inventory API running",
		})
	})

	router.GET("/inventory", handler.GetAllItems)
	router.GET("/inventory/:id", handler.GetItemByID)
	router.POST("/inventory", handler.CreateItem)
	router.PUT("/inventory/:id", handler.UpdateItem)
	router.DELETE("/inventory/:id", handler.DeleteItem)
}
