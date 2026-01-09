package service

import (
	"context"
	"wedo/internal/config"
)

type SMSService interface {
	SendSMS(ctx context.Context, phone, message string) error
	SendVerificationCode(ctx context.Context, phone string) error
}

type smsService struct {
	config config.SMSConfig
}

func NewSMSService() SMSService {
	return &smsService{}
}

func (s *smsService) SendSMS(ctx context.Context, phone, message string) error {
	// 实现阿里云短信发送逻辑
	return nil
}

func (s *smsService) SendVerificationCode(ctx context.Context, phone string) error {
	// 实现验证码发送逻辑
	return nil
}
