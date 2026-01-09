package repository

import (
	"time"
	"wedo/internal/model"

	"gorm.io/gorm"
)

type BillingRepository interface {
	CreateBilling(billing *model.Billing) error
	GetBillingByID(id string) (*model.Billing, error)
	GetBillingByDevice(deviceID string, startTime, endTime time.Time) ([]*model.Billing, error)
	UpdateBilling(billing *model.Billing) error
	GetUnpaidBillings() ([]*model.Billing, error)
}

type billingRepository struct {
	db *gorm.DB
}

func NewBillingRepository(db *gorm.DB) BillingRepository {
	return &billingRepository{db: db}
}

func (r *billingRepository) CreateBilling(billing *model.Billing) error {
	return r.db.Create(billing).Error
}

func (r *billingRepository) GetBillingByID(id string) (*model.Billing, error) {
	var billing model.Billing
	err := r.db.Where("id = ?", id).First(&billing).Error
	return &billing, err
}

func (r *billingRepository) GetBillingByDevice(deviceID string, startTime, endTime time.Time) ([]*model.Billing, error) {
	var billings []*model.Billing
	err := r.db.Where("device_id = ? AND start_time BETWEEN ? AND ?",
		deviceID, startTime, endTime).Find(&billings).Error
	return billings, err
}

func (r *billingRepository) UpdateBilling(billing *model.Billing) error {
	return r.db.Save(billing).Error
}

func (r *billingRepository) GetUnpaidBillings() ([]*model.Billing, error) {
	var billings []*model.Billing
	err := r.db.Where("status = ?", "unpaid").Find(&billings).Error
	return billings, err
}
