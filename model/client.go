package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// Client represents a software client registered for API activation.
type Client struct {
	Id              int            `json:"id" gorm:"primaryKey"`
	SoftwareId      string         `json:"software_id" gorm:"type:varchar(64);uniqueIndex"`
	CompanyName     string         `json:"company_name" gorm:"type:varchar(128);default:''"`
	BusinessLicense string         `json:"business_license" gorm:"type:varchar(128);default:''"`
	AdminName       string         `json:"admin_name" gorm:"type:varchar(64);default:''"`
	Phone           string         `json:"phone" gorm:"type:varchar(32);default:''"`
	Status          string         `json:"status" gorm:"type:varchar(32);default:'inactive'"`
	CreatedTime     int64          `json:"created_time" gorm:"bigint"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	ActivationCodes []string       `json:"activation_codes" gorm:"-"`
}

func (Client) TableName() string {
	return "client"
}

// GetAllClients returns all non-deleted clients with pagination.
func GetAllClients(pageInfo *common.PageInfo) ([]Client, int64, error) {
	var clients []Client
	var total int64

	baseQuery := DB.Model(&Client{})
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (pageInfo.Page - 1) * pageInfo.PageSize
	if err := baseQuery.Order("id desc").Offset(offset).Limit(pageInfo.PageSize).Find(&clients).Error; err != nil {
		return nil, 0, err
	}

	if err := FillClientStatuses(clients); err != nil {
		return nil, 0, err
	}

	if err := FillClientActivationCodes(clients); err != nil {
		return nil, 0, err
	}

	return clients, total, nil
}

// SearchClients searches clients by softwareId or companyName.
func SearchClients(pageInfo *common.PageInfo, softwareId, companyName string) ([]Client, int64, error) {
	var clients []Client
	var total int64

	query := DB.Model(&Client{})
	if strings.TrimSpace(softwareId) != "" {
		query = query.Where("software_id LIKE ?", "%"+strings.TrimSpace(softwareId)+"%")
	}
	if strings.TrimSpace(companyName) != "" {
		query = query.Where("company_name LIKE ?", "%"+strings.TrimSpace(companyName)+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (pageInfo.Page - 1) * pageInfo.PageSize
	if err := query.Order("id desc").Offset(offset).Limit(pageInfo.PageSize).Find(&clients).Error; err != nil {
		return nil, 0, err
	}

	if err := FillClientStatuses(clients); err != nil {
		return nil, 0, err
	}

	if err := FillClientActivationCodes(clients); err != nil {
		return nil, 0, err
	}

	return clients, total, nil
}

// AddClient inserts a new client.
func AddClient(client *Client) error {
	client.CreatedTime = common.GetTimestamp()
	return DB.Create(client).Error
}

// DeleteClient soft-deletes a client by id.
func DeleteClient(id int) error {
	return DB.Delete(&Client{Id: id}).Error
}

// GetClientById returns a client by primary key.
func GetClientById(id int) (client *Client, err error) {
	err = DB.Where("id = ?", id).First(&client).Error
	return client, err
}

// GetClientBySoftwareId returns a client by its unique software_id.
func GetClientBySoftwareId(softwareId string) (client *Client, err error) {
	err = DB.Where("software_id = ?", softwareId).First(&client).Error
	return client, err
}

// SoftwareIdExists checks whether a software_id is already registered.
func SoftwareIdExists(softwareId string) (bool, error) {
	var count int64
	if err := DB.Model(&Client{}).Where("software_id = ?", softwareId).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// SoftwareIdExistsExcludeId checks whether a software_id is taken by a different client.
func SoftwareIdExistsExcludeId(id int, softwareId string) (bool, error) {
	var count int64
	if err := DB.Model(&Client{}).Where("software_id = ? AND id <> ?", softwareId, id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

var allowedClientUpdateFields = map[string]bool{
	"software_id": true, "company_name": true, "business_license": true,
	"admin_name": true, "phone": true, "status": true,
}

// UpdateClientById updates a client's fields by primary key.
func UpdateClientById(id int, client *Client) error {
	updates := map[string]interface{}{
		"software_id":      client.SoftwareId,
		"company_name":     client.CompanyName,
		"business_license": client.BusinessLicense,
		"admin_name":       client.AdminName,
		"phone":            client.Phone,
		"status":           client.Status,
	}
	result := DB.Model(&Client{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// FillClientStatuses computes and sets the Status field for each client
// based on whether it has at least one valid activation binding.
func FillClientStatuses(clients []Client) error {
	for i := range clients {
		active, err := IsClientActive(clients[i].SoftwareId)
		if err != nil {
			return err
		}
		if active {
			clients[i].Status = "active"
		} else {
			clients[i].Status = "inactive"
		}
	}
	return nil
}

// FillClientActivationCodes populates the ActivationCodes field for each client
// from the junction table.
func FillClientActivationCodes(clients []Client) error {
	for i := range clients {
		activations, err := GetClientActivations(clients[i].SoftwareId)
		if err != nil {
			return err
		}
		codes := make([]string, 0, len(activations))
		for _, a := range activations {
			codes = append(codes, a.ActivationCode)
		}
		clients[i].ActivationCodes = codes
	}
	return nil
}
