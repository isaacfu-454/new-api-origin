package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// ClientActivation is a junction table linking clients to activation codes.
// No unique constraint — the same activation code can bind to multiple clients.
type ClientActivation struct {
	Id             int            `json:"id" gorm:"primaryKey"`
	SoftwareId     string         `json:"software_id" gorm:"type:varchar(64);index"`
	ActivationCode string         `json:"activation_code" gorm:"type:varchar(64);index"`
	CreatedTime    int64          `json:"created_time" gorm:"bigint"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

func (ClientActivation) TableName() string {
	return "client_activation"
}

// AddClientActivation binds a client to an activation code.
// If the binding already exists (active), it is idempotent.
// If the binding is soft-deleted, it restores it.
// Otherwise, it creates a new binding.
func AddClientActivation(softwareId, activationCode string) error {
	// Check for active binding first
	var existing ClientActivation
	err := DB.Where("software_id = ? AND activation_code = ?", softwareId, activationCode).First(&existing).Error
	if err == nil {
		return nil // idempotent
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	// Check for soft-deleted binding and restore it
	var deleted ClientActivation
	err = DB.Unscoped().Where("software_id = ? AND activation_code = ?", softwareId, activationCode).First(&deleted).Error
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
	ca := ClientActivation{
		SoftwareId:     softwareId,
		ActivationCode: activationCode,
		CreatedTime:    common.GetTimestamp(),
	}
	return DB.Create(&ca).Error
}

// UpdateClientStatusBySoftwareId sets a client's status based on activation bindings.
func UpdateClientStatusBySoftwareId(softwareId string) error {
	active, err := IsClientActive(softwareId)
	if err != nil {
		return err
	}
	status := "inactive"
	if active {
		status = "active"
	}
	return DB.Model(&Client{}).Where("software_id = ?", softwareId).Update("status", status).Error
}

// DeleteClientActivation soft-deletes a binding by id.
func DeleteClientActivation(id int) error {
	return DB.Delete(&ClientActivation{Id: id}).Error
}

// GetClientActivations returns all non-deleted bindings for a client.
func GetClientActivations(softwareId string) ([]ClientActivation, error) {
	var activations []ClientActivation
	err := DB.Where("software_id = ?", softwareId).Order("id desc").Find(&activations).Error
	return activations, err
}

// GetClientActivationById returns a single binding by primary key (including soft-deleted).
func GetClientActivationById(id int) (*ClientActivation, error) {
	var ca ClientActivation
	err := DB.Unscoped().Where("id = ?", id).First(&ca).Error
	return &ca, err
}

// IsClientActive returns true if the client has at least one binding
// whose activation code maps to a valid token.
func IsClientActive(softwareId string) (bool, error) {
	bindings, err := GetClientActivations(softwareId)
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

// GetSoftwareIdsByActivationCode returns all software IDs bound to a given activation code.
func GetSoftwareIdsByActivationCode(activationCode string) ([]string, error) {
	var softwareIds []string
	err := DB.Model(&ClientActivation{}).
		Where("activation_code = ?", activationCode).
		Pluck("software_id", &softwareIds).Error
	return softwareIds, err
}
