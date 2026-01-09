package billing

import (
	"context"
	"time"
	"wedo/internal/config"
	"wedo/internal/model"
	"wedo/internal/repository"

	"gorm.io/gorm"
)

type BillingService interface {
	CalculateBilling(ctx context.Context, deviceID string, startTime, endTime time.Time) (*model.BillingResult, error)
	applyTimeOfUsePricing(data []*model.DeviceData) *model.BillingResult
}

type billingService struct {
	dataRepo    repository.DataRepository
	billingRepo repository.BillingRepository
	config      config.BillingConfig
}

func NewBillingService(db *gorm.DB) BillingService {
	return &billingService{
		dataRepo:    repository.NewDataRepository(db),
		billingRepo: repository.NewBillingRepository(db),
	}
}

func (bs *billingService) CalculateBilling(ctx context.Context, deviceID string, startTime, endTime time.Time) (*model.BillingResult, error) {
	// 获取设备用电数据
	data, err := bs.dataRepo.GetDeviceData(deviceID, startTime, endTime)
	if err != nil {
		return nil, err
	}

	// 分时段电价计算
	result := bs.applyTimeOfUsePricing(data)

	return result, nil
}

func (bs *billingService) applyTimeOfUsePricing(data []*model.DeviceData) *model.BillingResult {
	result := &model.BillingResult{
		Breakdown: make(map[string]float64),
	}

	var peakUsage, normalUsage, valleyUsage float64

	for _, d := range data {
		hour := d.Timestamp.Hour()
		usage := d.ProcessedValue

		switch {
		case hour >= 8 && hour < 11 || hour >= 18 && hour < 21:
			// 尖峰时段
			peakUsage += usage
		case hour >= 7 && hour < 8 || hour >= 11 && hour < 18 || hour >= 21 && hour < 23:
			// 平时段
			normalUsage += usage
		default:
			// 谷时段
			valleyUsage += usage
		}
	}

	// 计算费用
	result.PeakUsage = peakUsage
	result.PeakAmount = peakUsage * bs.config.PeakPrice
	result.NormalUsage = normalUsage
	result.NormalAmount = normalUsage * bs.config.NormalPrice
	result.ValleyUsage = valleyUsage
	result.ValleyAmount = valleyUsage * bs.config.ValleyPrice

	result.TotalUsage = peakUsage + normalUsage + valleyUsage
	result.TotalAmount = result.PeakAmount + result.NormalAmount + result.ValleyAmount

	result.Breakdown["peak"] = result.PeakAmount
	result.Breakdown["normal"] = result.NormalAmount
	result.Breakdown["valley"] = result.ValleyAmount

	result.CreatedAt = time.Now()

	return result
}
