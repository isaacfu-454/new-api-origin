package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// DeviceActivation is a junction table linking devices to activation codes.
// No unique constraint — the same activation code can bind to multiple devices.
type DeviceActivation struct {
	Id             int            `json:"id" gorm:"primaryKey"`
	DeviceId       string         `json:"device_id" gorm:"type:varchar(64);index"`
	ActivationCode string         `json:"activation_code" gorm:"type:varchar(64);index"`
	CreatedTime    int64          `json:"created_time" gorm:"bigint"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

func (DeviceActivation) TableName() string {
	return "device_activation"
}

// AddDeviceActivation binds a device to an activation code.
// If the binding already exists (active), it is idempotent.
// If the binding is soft-deleted, it restores it.
// Otherwise, it creates a new binding.
func AddDeviceActivation(deviceId, activationCode string) error {
	// Check for active binding first
	var existing DeviceActivation
	err := DB.Where("device_id = ? AND activation_code = ?", deviceId, activationCode).First(&existing).Error
	if err == nil {
		return nil // idempotent
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	// Check for soft-deleted binding and restore it
	var deleted DeviceActivation
	err = DB.Unscoped().Where("device_id = ? AND activation_code = ?", deviceId, activationCode).First(&deleted).Error
	if err == nil && deleted.DeletedAt.Valid {
		return DB.Unscoped().Model(&deleted).Updates(map[string]interface{}{
			"deleted_at":   nil,
			"created_time": common.GetTimestamp(),
		}).Error
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	// Create new binding
	da := DeviceActivation{
		DeviceId:       deviceId,
		ActivationCode: activationCode,
		CreatedTime:    common.GetTimestamp(),
	}
	return DB.Create(&da).Error
}

// UpdateDeviceStatusByDeviceId sets a device's status based on activation bindings.
func UpdateDeviceStatusByDeviceId(deviceId string) error {
	active, err := IsDeviceActive(deviceId)
	if err != nil {
		return err
	}
	status := "inactive"
	if active {
		status = "active"
	}
	return DB.Model(&Device{}).Where("device_id = ?", deviceId).Update("status", status).Error
}

// DeleteDeviceActivation soft-deletes a binding by id.
func DeleteDeviceActivation(id int) error {
	return DB.Delete(&DeviceActivation{Id: id}).Error
}

// GetDeviceActivations returns all non-deleted bindings for a device.
func GetDeviceActivations(deviceId string) ([]DeviceActivation, error) {
	var activations []DeviceActivation
	err := DB.Where("device_id = ?", deviceId).Order("id desc").Find(&activations).Error
	return activations, err
}

// GetDeviceActivationById returns a single binding by primary key (including soft-deleted).
func GetDeviceActivationById(id int) (*DeviceActivation, error) {
	var da DeviceActivation
	err := DB.Unscoped().Where("id = ?", id).First(&da).Error
	return &da, err
}

// IsDeviceActive returns true if the device has at least one binding
// whose activation code maps to a valid token.
func IsDeviceActive(deviceId string) (bool, error) {
	bindings, err := GetDeviceActivations(deviceId)
	if err != nil {
		return false, err
	}
	for _, b := range bindings {
		if isTokenValidForBinding(b.ActivationCode) {
			return true, nil
		}
	}
	return false, nil
}

// GetDeviceIdsByActivationCode returns all device IDs bound to a given activation code.
func GetDeviceIdsByActivationCode(activationCode string) ([]string, error) {
	var deviceIds []string
	err := DB.Model(&DeviceActivation{}).
		Where("activation_code = ?", activationCode).
		Pluck("device_id", &deviceIds).Error
	return deviceIds, err
}

// IsActivationCodeValid checks whether an activation code maps to a
// currently-valid token. A token is valid when enabled and not expired/exhausted.
func IsActivationCodeValid(activationCode string) bool {
	return isTokenValidForBinding(activationCode)
}

// isTokenValidForBinding checks whether an activation code maps to a
// currently-valid token. A token is valid when enabled and not expired/exhausted.
func isTokenValidForBinding(activationCode string) bool {
	token, err := GetTokenByActivationCode(activationCode)
	if err != nil {
		return false
	}
	if token.Status != common.TokenStatusEnabled {
		return false
	}
	nowTs := common.GetTimestamp()
	if token.ExpiredTime != -1 && token.ExpiredTime <= nowTs {
		return false
	}
	if !token.UnlimitedQuota && token.RemainQuota <= 0 {
		return false
	}
	return true
}
