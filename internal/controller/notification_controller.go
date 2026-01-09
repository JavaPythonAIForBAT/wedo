package controller

import (
	"wedo/internal/model"
	"wedo/internal/notification"
	"wedo/pkg/utils"

	"github.com/gin-gonic/gin"
)

type NotificationController struct {
	notificationService notification.NotificationService
}

func NewNotificationController(notificationService notification.NotificationService) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
	}
}

func (nc *NotificationController) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/notifications")
	{
		api.POST("/alert", nc.SendAlert)
	}
}

func (nc *NotificationController) SendAlert(c *gin.Context) {
	var alert model.Alert
	if err := c.ShouldBindJSON(&alert); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	err := nc.notificationService.SendAlert(c.Request.Context(), &alert)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, gin.H{"message": "Alert sent successfully"})
}
