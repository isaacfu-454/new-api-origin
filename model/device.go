package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// Device represents a hardware device registered for API activation.
type Device struct {
	Id              int            `json:"id" gorm:"primaryKey"`
	Name            string         `json:"name" gorm:"type:varchar(128);default:''"`
	DeviceId        string         `json:"device_id" gorm:"type:varchar(64);uniqueIndex"`
	Status          string         `json:"status" gorm:"type:varchar(32);default:'inactive'"`
	CompanyName     string         `json:"company_name" gorm:"type:varchar(128);default:''"`
	BusinessLicense string         `json:"business_license" gorm:"type:varchar(128);default:''"`
	AdminName       string         `json:"admin_name" gorm:"type:varchar(64);default:''"`
	Phone           string         `json:"phone" gorm:"type:varchar(32);default:''"`
	CreatedTime     int64          `json:"created_time" gorm:"bigint"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	ActivationCodes []string       `json:"activation_codes" gorm:"-"`
}

func (Device) TableName() string {
	return "device"
}

// GetAllDevices returns all non-deleted devices with pagination.
func GetAllDevices(pageInfo *common.PageInfo) ([]Device, int64, error) {
	var devices []Device
	var total int64

	baseQuery := DB.Model(&Device{})
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (pageInfo.Page - 1) * pageInfo.PageSize
	if err := baseQuery.Order("id desc").Offset(offset).Limit(pageInfo.PageSize).Find(&devices).Error; err != nil {
		return nil, 0, err
	}

	if err := FillDeviceStatuses(devices); err != nil {
		return nil, 0, err
	}

	if err := FillDeviceActivationCodes(devices); err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

// SearchDevices searches devices by name, deviceId, or companyName.
func SearchDevices(pageInfo *common.PageInfo, name, deviceId, companyName string) ([]Device, int64, error) {
	var devices []Device
	var total int64

	query := DB.Model(&Device{})
	if strings.TrimSpace(name) != "" {
		query = query.Where("name LIKE ?", "%"+strings.TrimSpace(name)+"%")
	}
	if strings.TrimSpace(deviceId) != "" {
		query = query.Where("device_id LIKE ?", "%"+strings.TrimSpace(deviceId)+"%")
	}
	if strings.TrimSpace(companyName) != "" {
		query = query.Where("company_name LIKE ?", "%"+strings.TrimSpace(companyName)+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (pageInfo.Page - 1) * pageInfo.PageSize
	if err := query.Order("id desc").Offset(offset).Limit(pageInfo.PageSize).Find(&devices).Error; err != nil {
		return nil, 0, err
	}

	if err := FillDeviceStatuses(devices); err != nil {
		return nil, 0, err
	}

	if err := FillDeviceActivationCodes(devices); err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

// AddDevice inserts a new device.
func AddDevice(device *Device) error {
	device.CreatedTime = common.GetTimestamp()
	return DB.Create(device).Error
}

// DeleteDevice soft-deletes a device by id.
func DeleteDevice(id int) error {
	return DB.Delete(&Device{Id: id}).Error
}

// GetDeviceById returns a device by primary key.
func GetDeviceById(id int) (device *Device, err error) {
	err = DB.Where("id = ?", id).First(&device).Error
	return device, err
}

// GetDeviceByDeviceId returns a device by its unique device_id.
func GetDeviceByDeviceId(deviceId string) (device *Device, err error) {
	err = DB.Where("device_id = ?", deviceId).First(&device).Error
	return device, err
}

// DeviceIdExists checks whether a device_id is already registered.
func DeviceIdExists(deviceId string) (bool, error) {
	var count int64
	if err := DB.Model(&Device{}).Where("device_id = ?", deviceId).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// DeviceIdExistsExcludeId checks whether a device_id is taken by a different device.
func DeviceIdExistsExcludeId(id int, deviceId string) (bool, error) {
	var count int64
	if err := DB.Model(&Device{}).Where("device_id = ? AND id <> ?", deviceId, id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

var allowedDeviceUpdateFields = map[string]bool{
	"name": true, "device_id": true, "status": true,
	"company_name": true, "business_license": true,
	"admin_name": true, "phone": true,
}

// UpdateDeviceById updates a device's fields by primary key.
func UpdateDeviceById(id int, device *Device) error {
	updates := map[string]interface{}{
		"name":             device.Name,
		"device_id":        device.DeviceId,
		"status":           device.Status,
		"company_name":     device.CompanyName,
		"business_license": device.BusinessLicense,
		"admin_name":       device.AdminName,
		"phone":            device.Phone,
	}
	result := DB.Model(&Device{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateDeviceInfoByDeviceId partially updates a device's info fields by device_id.
// Only allowed fields are accepted; unknown keys are silently dropped.
func UpdateDeviceInfoByDeviceId(deviceId string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	filtered := make(map[string]interface{}, len(updates))
	for k, v := range updates {
		if allowedDeviceUpdateFields[k] {
			filtered[k] = v
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	result := DB.Model(&Device{}).Where("device_id = ?", deviceId).Updates(filtered)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// FillDeviceStatuses computes and sets the Status field for each device
// based on whether it has at least one valid activation binding.
func FillDeviceStatuses(devices []Device) error {
	for i := range devices {
		active, err := IsDeviceActive(devices[i].DeviceId)
		if err != nil {
			return err
		}
		if active {
			devices[i].Status = "active"
		} else {
			devices[i].Status = "inactive"
		}
	}
	return nil
}

// FillDeviceActivationCodes populates the ActivationCodes field for each device
// from the junction table.
func FillDeviceActivationCodes(devices []Device) error {
	for i := range devices {
		activations, err := GetDeviceActivations(devices[i].DeviceId)
		if err != nil {
			return err
		}
		codes := make([]string, 0, len(activations))
		for _, a := range activations {
			codes = append(codes, a.ActivationCode)
		}
		devices[i].ActivationCodes = codes
	}
	return nil
}
