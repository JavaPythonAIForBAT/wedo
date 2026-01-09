package model

import (
	"time"
)

type Device struct {
	ID           string             `json:"id" gorm:"primaryKey"`
	Name         string             `json:"name"`
	Address      string             `json:"address"`
	Type         string             `json:"type"`
	Status       string             `json:"status"`
	Coefficients map[string]float64 `json:"coefficients" gorm:"serializer:json"`
	LastSeen     time.Time          `json:"last_seen"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

type DeviceData struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	DeviceID       string    `json:"device_id"`
	Timestamp      time.Time `json:"timestamp"`
	RawValue       float64   `json:"raw_value"`
	ProcessedValue float64   `json:"processed_value"`
	DataType       string    `json:"data_type"`
	CreatedAt      time.Time `json:"created_at"`
}

type DailyAggregation struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	DeviceID   string    `json:"device_id"`
	Date       time.Time `json:"date"`
	TotalValue float64   `json:"total_value"`
	MaxValue   float64   `json:"max_value"`
	MinValue   float64   `json:"min_value"`
	AvgValue   float64   `json:"avg_value"`
	CreatedAt  time.Time `json:"created_at"`
}

type Alert struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	DeviceID  string    `json:"device_id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Phone     string    `json:"phone"`
	OpenID    string    `json:"open_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type Billing struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	DeviceID  string    `json:"device_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Usage     float64   `json:"usage"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BillingNotification struct {
	DeviceID string    `json:"device_id"`
	UserID   string    `json:"user_id"`
	Amount   float64   `json:"amount"`
	DueDate  time.Time `json:"due_date"`
	Message  string    `json:"message"`
}

type WeChatTemplate struct {
	TemplateID string            `json:"template_id"`
	Data       map[string]string `json:"data"`
	URL        string            `json:"url,omitempty"`
}
