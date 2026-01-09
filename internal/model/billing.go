package model

import (
	"time"
)

type BillingResult struct {
	DeviceID     string             `json:"device_id"`
	StartTime    time.Time          `json:"start_time"`
	EndTime      time.Time          `json:"end_time"`
	TotalUsage   float64            `json:"total_usage"`
	TotalAmount  float64            `json:"total_amount"`
	PeakUsage    float64            `json:"peak_usage"`
	PeakAmount   float64            `json:"peak_amount"`
	NormalUsage  float64            `json:"normal_usage"`
	NormalAmount float64            `json:"normal_amount"`
	ValleyUsage  float64            `json:"valley_usage"`
	ValleyAmount float64            `json:"valley_amount"`
	Breakdown    map[string]float64 `json:"breakdown"`
	CreatedAt    time.Time          `json:"created_at"`
}
