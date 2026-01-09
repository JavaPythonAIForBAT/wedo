package notification

import (
	"context"
	"wedo/internal/config"
	"wedo/internal/model"
	"wedo/internal/service"
	"wedo/internal/websocket"
	"wedo/pkg/redis"
)

type NotificationService interface {
	SendAlert(ctx context.Context, alert *model.Alert) error
	SendBillingNotification(ctx context.Context, billing *model.BillingNotification) error
	SendDeviceAlert(ctx context.Context, deviceID string, alertType string) error
}

type notificationService struct {
	smsService    service.SMSService
	wechatService service.WeChatService
	wsHub         *websocket.Hub
	redisClient   *redis.RedisClient
	config        config.NotificationConfig
}

func NewNotificationService(redisClient interface{}) NotificationService {
	// 类型断言
	rc, ok := redisClient.(*redis.RedisClient)
	if !ok {
		panic("invalid redis client type")
	}

	return &notificationService{
		smsService:    service.NewSMSService(),
		wechatService: service.NewWeChatService(),
		wsHub:         websocket.NewHub(),
		redisClient:   rc,
	}
}

func (ns *notificationService) SendAlert(ctx context.Context, alert *model.Alert) error {
	// 并发发送多种通知
	go ns.smsService.SendSMS(ctx, alert.Phone, alert.Message)
	go ns.wechatService.SendMessage(ctx, alert.OpenID, alert.Message)
	go ns.wsHub.Broadcast(alert.DeviceID, alert)

	return nil
}

func (ns *notificationService) SendBillingNotification(ctx context.Context, billing *model.BillingNotification) error {
	// 实现计费通知逻辑
	return nil
}

func (ns *notificationService) SendDeviceAlert(ctx context.Context, deviceID string, alertType string) error {
	// 实现设备告警逻辑
	return nil
}
