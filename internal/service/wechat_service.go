package service

import (
	"context"
	"wedo/internal/config"
	"wedo/internal/model"
)

type WeChatService interface {
	SendMessage(ctx context.Context, openID, message string) error
	SendTemplateMessage(ctx context.Context, openID string, template *model.WeChatTemplate) error
	GetAccessToken(ctx context.Context) (string, error)
}

type wechatService struct {
	config config.WeChatConfig
}

func NewWeChatService() WeChatService {
	return &wechatService{}
}

func (w *wechatService) SendMessage(ctx context.Context, openID, message string) error {
	// 实现微信消息发送逻辑
	return nil
}

func (w *wechatService) SendTemplateMessage(ctx context.Context, openID string, template *model.WeChatTemplate) error {
	// 实现微信模板消息发送逻辑
	return nil
}

func (w *wechatService) GetAccessToken(ctx context.Context) (string, error) {
	// 实现获取微信访问令牌逻辑
	return "", nil
}
