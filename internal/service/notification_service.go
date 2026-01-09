package service

import (
	"context"
	"wedo/internal/config"
	"wedo/internal/model"
	"wedo/internal/websocket"
	"wedo/pkg/redis"
)

type NotificationService interface {
	SendAlert(ctx context.Context, alert *model.Alert) error
	SendBillingNotification(ctx context.Context, billing *model.BillingNotification) error
	SendDeviceAlert(ctx context.Context, deviceID string, alertType string) error
}

type notificationService struct {
	smsService    SMSService
	wechatService WeChatService
	wsHub         *websocket.Hub
	redisClient   *redis.RedisClient
	config        config.NotificationConfig
}

func NewNotificationService(redisClient *redis.RedisClient) NotificationService {
	return &notificationService{
		smsService:    NewSMSService(),
		wechatService: NewWeChatService(),
		wsHub:         websocket.NewHub(),
		redisClient:   redisClient,
	}
}

func (ns *notificationService) SendAlert(ctx context.Context, alert *model.Alert) error {
	go ns.smsService.SendSMS(ctx, alert.Phone, alert.Message)
	go ns.wechatService.SendMessage(ctx, alert.OpenID, alert.Message)
	go ns.wsHub.Broadcast(alert.DeviceID, alert)
	return nil
}

func (ns *notificationService) SendBillingNotification(ctx context.Context, billing *model.BillingNotification) error {
	return nil
}

func (ns *notificationService) SendDeviceAlert(ctx context.Context, deviceID string, alertType string) error {
	return nil
}
