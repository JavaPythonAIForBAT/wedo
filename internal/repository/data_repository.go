package repository

import (
	"time"
	"wedo/internal/model"

	"gorm.io/gorm"
)

type DataRepository interface {
	SaveMinuteData(deviceID string, data map[string]float64) error
	GetDeviceData(deviceID string, startTime, endTime time.Time) ([]*model.DeviceData, error)
	GetLatestData(deviceID string) (*model.DeviceData, error)
	AggregateDailyData(deviceID string, date time.Time) (*model.DailyAggregation, error)
	DeleteOldData(before time.Time) error
}

type dataRepository struct {
	db *gorm.DB
}

func NewDataRepository(db *gorm.DB) DataRepository {
	return &dataRepository{db: db}
}

func (r *dataRepository) SaveMinuteData(deviceID string, data map[string]float64) error {
	// 实现保存分钟数据的逻辑
	return nil
}

func (r *dataRepository) GetDeviceData(deviceID string, startTime, endTime time.Time) ([]*model.DeviceData, error) {
	var data []*model.DeviceData
	err := r.db.Where("device_id = ? AND timestamp BETWEEN ? AND ?",
		deviceID, startTime, endTime).Find(&data).Error
	return data, err
}

func (r *dataRepository) GetLatestData(deviceID string) (*model.DeviceData, error) {
	var data model.DeviceData
	err := r.db.Where("device_id = ?", deviceID).Order("timestamp DESC").First(&data).Error
	return &data, err
}

func (r *dataRepository) AggregateDailyData(deviceID string, date time.Time) (*model.DailyAggregation, error) {
	// 实现日聚合逻辑
	return nil, nil
}

func (r *dataRepository) DeleteOldData(before time.Time) error {
	return r.db.Where("timestamp < ?", before).Delete(&model.DeviceData{}).Error
}
