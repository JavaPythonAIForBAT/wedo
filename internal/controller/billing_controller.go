package controller

import (
	"time"
	"wedo/internal/billing"
	"wedo/pkg/utils"

	"github.com/gin-gonic/gin"
)

type BillingController struct {
	billingService billing.BillingService
}

func NewBillingController(billingService billing.BillingService) *BillingController {
	return &BillingController{
		billingService: billingService,
	}
}

func (bc *BillingController) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/billing")
	{
		api.GET("/calculate/:deviceId", bc.CalculateBilling)
	}
}

func (bc *BillingController) CalculateBilling(c *gin.Context) {
	deviceID := c.Param("deviceId")

	// 解析时间参数
	startTimeStr := c.DefaultQuery("start", "")
	endTimeStr := c.DefaultQuery("end", "")

	startTime, err := time.Parse("2006-01-02 15:04:05", startTimeStr)
	if err != nil {
		utils.BadRequest(c, "Invalid start time format")
		return
	}

	endTime, err := time.Parse("2006-01-02 15:04:05", endTimeStr)
	if err != nil {
		utils.BadRequest(c, "Invalid end time format")
		return
	}

	result, err := bc.billingService.CalculateBilling(c.Request.Context(), deviceID, startTime, endTime)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, result)
}
