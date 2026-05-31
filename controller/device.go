package controller

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// --- Request DTOs ---

type deviceRequest struct {
	Name            string `json:"name"`
	DeviceId        string `json:"deviceId"`
	Status          string `json:"status"`
	CompanyName     string `json:"companyName"`
	BusinessLicense string `json:"businessLicense"`
	AdminName       string `json:"adminName"`
	Phone           string `json:"phone"`
}

type deviceInfoUpdateRequest struct {
	DeviceId        string  `json:"deviceId"`
	CompanyName     *string `json:"companyName,omitempty"`
	BusinessLicense *string `json:"businessLicense,omitempty"`
	AdminName       *string `json:"adminName,omitempty"`
	Phone           *string `json:"phone,omitempty"`
	Status          *string `json:"status,omitempty"`
}

type deviceActivateRequest struct {
	DeviceId       string `json:"deviceId"`
	ActivationCode string `json:"activationCode"`
}

// --- Admin handlers ---

func GetAllDevices(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	devices, total, err := model.GetAllDevices(pageInfo)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(devices)
	common.ApiSuccess(c, pageInfo)
}

func SearchDevices(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	name := strings.TrimSpace(c.Query("name"))
	deviceId := strings.TrimSpace(c.Query("device_id"))
	companyName := strings.TrimSpace(c.Query("company_name"))

	devices, total, err := model.SearchDevices(pageInfo, name, deviceId, companyName)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(devices)
	common.ApiSuccess(c, pageInfo)
}

func GetDevice(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	device, err := model.GetDeviceById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, device)
}

func AddDevice(c *gin.Context) {
	var req deviceRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.DeviceId = strings.TrimSpace(req.DeviceId)
	if req.DeviceId == "" {
		common.ApiErrorMsg(c, "Device ID is required")
		return
	}
	exists, err := model.DeviceIdExists(req.DeviceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if exists {
		common.ApiErrorMsg(c, "Device ID already exists")
		return
	}

	if err := model.AddDevice(&model.Device{
		Name:            req.Name,
		DeviceId:        req.DeviceId,
		Status:          req.Status,
		CompanyName:     req.CompanyName,
		BusinessLicense: req.BusinessLicense,
		AdminName:       req.AdminName,
		Phone:           req.Phone,
	}); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func UpdateDevice(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}

	var req deviceRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.DeviceId = strings.TrimSpace(req.DeviceId)
	if req.DeviceId == "" {
		common.ApiErrorMsg(c, "Device ID is required")
		return
	}
	exists, err := model.DeviceIdExistsExcludeId(id, req.DeviceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if exists {
		common.ApiErrorMsg(c, "Device ID already exists")
		return
	}

	if err := model.UpdateDeviceById(id, &model.Device{
		Name:            req.Name,
		DeviceId:        req.DeviceId,
		Status:          req.Status,
		CompanyName:     req.CompanyName,
		BusinessLicense: req.BusinessLicense,
		AdminName:       req.AdminName,
		Phone:           req.Phone,
	}); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func DeleteDevice(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.DeleteDevice(id); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// --- Public handlers ---

func GetDeviceStatus(c *gin.Context) {
	deviceId := strings.TrimSpace(c.Query("deviceId"))
	if deviceId == "" {
		common.ApiErrorMsg(c, "Device ID is required")
		return
	}
	device, err := model.GetDeviceByDeviceId(deviceId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			common.ApiSuccess(c, gin.H{
				"exists":         false,
				"hasCompanyInfo": false,
				"isActive":       false,
			})
			return
		}
		common.ApiError(c, err)
		return
	}

	hasCompanyInfo := strings.TrimSpace(device.CompanyName) != "" ||
		strings.TrimSpace(device.BusinessLicense) != "" ||
		strings.TrimSpace(device.AdminName) != "" ||
		strings.TrimSpace(device.Phone) != ""

	isActive, err := model.IsDeviceActive(deviceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	common.ApiSuccess(c, gin.H{
		"exists":         true,
		"hasCompanyInfo": hasCompanyInfo,
		"isActive":       isActive,
	})
}

func CheckActivationCodeStatus(c *gin.Context) {
	activationCode := strings.TrimSpace(c.Query("activationCode"))
	if activationCode == "" {
		common.ApiErrorMsg(c, "Activation code is required")
		return
	}

	common.ApiSuccess(c, gin.H{
		"valid": model.IsActivationCodeValid(activationCode),
	})
}

func SetDeviceInfo(c *gin.Context) {
	var req deviceInfoUpdateRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.DeviceId = strings.TrimSpace(req.DeviceId)
	if req.DeviceId == "" {
		common.ApiErrorMsg(c, "Device ID is required")
		return
	}

	updates := map[string]interface{}{}
	if req.CompanyName != nil {
		updates["company_name"] = strings.TrimSpace(*req.CompanyName)
	}
	if req.BusinessLicense != nil {
		updates["business_license"] = strings.TrimSpace(*req.BusinessLicense)
	}
	if req.AdminName != nil {
		updates["admin_name"] = strings.TrimSpace(*req.AdminName)
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.Status != nil {
		updates["status"] = strings.TrimSpace(*req.Status)
	}
	if len(updates) == 0 {
		common.ApiErrorMsg(c, "At least one update field is required")
		return
	}

	if err := model.UpdateDeviceInfoByDeviceId(req.DeviceId, updates); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			common.ApiErrorMsg(c, "Device not found")
			return
		}
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func ActivateDevice(c *gin.Context) {
	var req deviceActivateRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.DeviceId = strings.TrimSpace(req.DeviceId)
	req.ActivationCode = strings.TrimSpace(req.ActivationCode)
	if req.DeviceId == "" {
		common.ApiErrorMsg(c, "Device ID is required")
		return
	}
	if req.ActivationCode == "" {
		common.ApiErrorMsg(c, "Activation code is required")
		return
	}

	token, err := model.GetTokenByActivationCode(req.ActivationCode)
	if err != nil {
		common.ApiErrorMsg(c, "Invalid activation code")
		return
	}
	if token.Status != common.TokenStatusEnabled {
		common.ApiErrorMsg(c, "Activation code is disabled")
		return
	}
	nowTs := common.GetTimestamp()
	if token.ExpiredTime != -1 && token.ExpiredTime <= nowTs {
		common.ApiErrorMsg(c, "Activation code has expired")
		return
	}
	if !token.UnlimitedQuota && token.RemainQuota <= 0 {
		common.ApiErrorMsg(c, "Activation code quota exceeded")
		return
	}
	userCache, err := model.GetUserCache(token.UserId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if userCache.Status != common.UserStatusEnabled {
		common.ApiErrorMsg(c, "Activation code user is disabled")
		return
	}

	if err := model.AddDeviceActivation(req.DeviceId, req.ActivationCode); err != nil {
		common.ApiError(c, err)
		return
	}

	// Recalculate and update device status
	if err := model.UpdateDeviceStatusByDeviceId(req.DeviceId); err != nil {
		common.SysError("failed to update device status: " + err.Error())
	}

	expiresAt := token.ExpiredTime
	if expiresAt == -1 {
		expiresAt = 0
	}

	common.ApiSuccess(c, gin.H{
		"apiKey": "sk-" + token.Key,
		"token": gin.H{
			"name":               token.Name,
			"expiresAt":          expiresAt,
			"totalGranted":       token.RemainQuota + token.UsedQuota,
			"totalUsed":          token.UsedQuota,
			"totalAvailable":     token.RemainQuota,
			"unlimitedQuota":     token.UnlimitedQuota,
			"modelLimits":        token.GetModelLimitsMap(),
			"modelLimitsEnabled": token.ModelLimitsEnabled,
			"activationCode":     token.ActivationCode,
		},
	})
}

// --- Activation binding management ---

func GetDeviceActivations(c *gin.Context) {
	deviceId := c.Param("id")
	id, err := strconv.Atoi(deviceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	device, err := model.GetDeviceById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	activations, err := model.GetDeviceActivations(device.DeviceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, activations)
}

func DeleteDeviceActivation(c *gin.Context) {
	activationId, err := strconv.Atoi(c.Param("activationId"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Look up the binding to get the device_id before deletion
	binding, err := model.GetDeviceActivationById(activationId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.DeleteDeviceActivation(activationId); err != nil {
		common.ApiError(c, err)
		return
	}
	// Recalculate and update device status
	_ = model.UpdateDeviceStatusByDeviceId(binding.DeviceId)
	common.ApiSuccess(c, nil)
}

func AddDeviceActivationBinding(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	device, err := model.GetDeviceById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	var req deviceActivateRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.ActivationCode = strings.TrimSpace(req.ActivationCode)
	if req.ActivationCode == "" {
		common.ApiErrorMsg(c, "Activation code is required")
		return
	}

	// Validate the activation code token
	token, err := model.GetTokenByActivationCode(req.ActivationCode)
	if err != nil {
		common.ApiErrorMsg(c, "Invalid activation code")
		return
	}
	if token.Status != common.TokenStatusEnabled {
		common.ApiErrorMsg(c, "Activation code is disabled")
		return
	}
	nowTs := common.GetTimestamp()
	if token.ExpiredTime != -1 && token.ExpiredTime <= nowTs {
		common.ApiErrorMsg(c, "Activation code has expired")
		return
	}
	if !token.UnlimitedQuota && token.RemainQuota <= 0 {
		common.ApiErrorMsg(c, "Activation code quota exceeded")
		return
	}

	if err := model.AddDeviceActivation(device.DeviceId, req.ActivationCode); err != nil {
		common.ApiError(c, err)
		return
	}

	// Recalculate and update device status
	if err := model.UpdateDeviceStatusByDeviceId(device.DeviceId); err != nil {
		common.ApiError(c, err)
		return
	}

	common.ApiSuccess(c, nil)
}
