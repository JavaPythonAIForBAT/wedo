package repository

import (
	"wedo/internal/model"
)

type DeviceRepository interface {
	Create(device *model.Device) error
	GetByID(id string) (*model.Device, error)
	GetByAddress(address string) (*model.Device, error)
	Update(device *model.Device) error
	Delete(id string) error
	List(offset, limit int) ([]*model.Device, error)
	GetActiveDevices() ([]*model.Device, error)
}
