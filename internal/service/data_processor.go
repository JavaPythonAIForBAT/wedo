package service

import (
	"context"
	"wedo/internal/modbus"
	"wedo/internal/model"
	"wedo/internal/repository"
)

type DataProcessor struct {
	deviceRepo   repository.DeviceRepository
	dataRepo     repository.DataRepository
	modbusClient modbus.ModbusClient
}

func (dp *DataProcessor) ProcessDeviceData(ctx context.Context, deviceID string) error {
	// 读取设备数据
	rawData, err := dp.modbusClient.ReadHoldingRegisters(0, 10)
	if err != nil {
		return err
	}

	// 应用系数和偏移量处理
	processedData := dp.applyCoefficients(rawData)

	// 存储5分钟粒度数据
	return dp.dataRepo.SaveMinuteData(deviceID, processedData)
}

func (dp *DataProcessor) applyCoefficients(data []byte) map[string]float64 {
	// 实现系数和偏移量应用逻辑
	return make(map[string]float64)
}

type DeviceService interface {
	GetDeviceData(ctx context.Context, deviceID, startTime, endTime string) ([]*model.DeviceData, error)
	GetDeviceByID(ctx context.Context, deviceID string) (*model.Device, error)
	ListDevices(ctx context.Context) ([]*model.Device, error)
	UpdateDevice(ctx context.Context, device *model.Device) error
	GetRealtimeData(ctx context.Context, deviceID string) (*model.DeviceData, error)
}

type JobService interface {
	Execute(ctx context.Context) error
	GetJobID() string
	GetStatus() string
}
