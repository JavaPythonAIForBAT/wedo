package scheduler

import (
	"context"
	"fmt"
	"time"
	"wedo/internal/billing"
	"wedo/internal/model"
	"wedo/internal/notification"
)

type BillingJob struct {
	billingService      billing.BillingService
	notificationService notification.NotificationService
}

func NewBillingJob(billingService billing.BillingService, notificationService notification.NotificationService) *BillingJob {
	return &BillingJob{
		billingService:      billingService,
		notificationService: notificationService,
	}
}

func (j *BillingJob) Execute(ctx context.Context) error {
	// 每日计费任务
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)

	// 获取所有设备
	deviceIDs := []string{"device1", "device2", "device3"} // 实际应该从数据库获取

	for _, deviceID := range deviceIDs {
		result, err := j.billingService.CalculateBilling(ctx, deviceID, startTime, endTime)
		if err != nil {
			continue
		}

		// 发送计费通知
		notification := &model.BillingNotification{
			DeviceID: deviceID,
			Amount:   result.TotalAmount,
			DueDate:  endTime.Add(7 * 24 * time.Hour),
			Message:  fmt.Sprintf("您的电费为 %.2f 元", result.TotalAmount),
		}

		j.notificationService.SendBillingNotification(ctx, notification)
	}

	return nil
}

func (j *BillingJob) GetJobID() string {
	return "daily_billing"
}

func (j *BillingJob) GetStatus() string {
	return "running"
}
