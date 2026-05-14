package controller

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

// --- Request DTOs ---

type clientRequest struct {
	SoftwareId      string `json:"softwareId"`
	CompanyName     string `json:"companyName"`
	BusinessLicense string `json:"businessLicense"`
	AdminName       string `json:"adminName"`
	Phone           string `json:"phone"`
	Status          string `json:"status"`
}

// --- Admin handlers ---

func GetAllClients(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	clients, total, err := model.GetAllClients(pageInfo)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(clients)
	common.ApiSuccess(c, pageInfo)
}

func SearchClients(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	softwareId := strings.TrimSpace(c.Query("software_id"))
	companyName := strings.TrimSpace(c.Query("company_name"))

	clients, total, err := model.SearchClients(pageInfo, softwareId, companyName)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(clients)
	common.ApiSuccess(c, pageInfo)
}

func GetClient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	client, err := model.GetClientById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, client)
}

func AddClient(c *gin.Context) {
	var req clientRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.SoftwareId = strings.TrimSpace(req.SoftwareId)
	if req.SoftwareId == "" {
		common.ApiErrorMsg(c, "Software ID is required")
		return
	}
	exists, err := model.SoftwareIdExists(req.SoftwareId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if exists {
		common.ApiErrorMsg(c, "Software ID already exists")
		return
	}

	if err := model.AddClient(&model.Client{
		SoftwareId:      req.SoftwareId,
		CompanyName:     req.CompanyName,
		BusinessLicense: req.BusinessLicense,
		AdminName:       req.AdminName,
		Phone:           req.Phone,
		Status:          req.Status,
	}); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func UpdateClient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}

	var req clientRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.SoftwareId = strings.TrimSpace(req.SoftwareId)
	if req.SoftwareId == "" {
		common.ApiErrorMsg(c, "Software ID is required")
		return
	}
	exists, err := model.SoftwareIdExistsExcludeId(id, req.SoftwareId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if exists {
		common.ApiErrorMsg(c, "Software ID already exists")
		return
	}

	if err := model.UpdateClientById(id, &model.Client{
		SoftwareId:      req.SoftwareId,
		CompanyName:     req.CompanyName,
		BusinessLicense: req.BusinessLicense,
		AdminName:       req.AdminName,
		Phone:           req.Phone,
		Status:          req.Status,
	}); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func DeleteClient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.DeleteClient(id); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// --- Activation binding management ---

func GetClientActivations(c *gin.Context) {
	clientId := c.Param("id")
	id, err := strconv.Atoi(clientId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	client, err := model.GetClientById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	activations, err := model.GetClientActivations(client.SoftwareId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, activations)
}

func DeleteClientActivation(c *gin.Context) {
	activationId, err := strconv.Atoi(c.Param("activationId"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Look up the binding to get the software_id before deletion
	binding, err := model.GetClientActivationById(activationId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.DeleteClientActivation(activationId); err != nil {
		common.ApiError(c, err)
		return
	}
	// Recalculate and update client status
	_ = model.UpdateClientStatusBySoftwareId(binding.SoftwareId)
	common.ApiSuccess(c, nil)
}

func AddClientActivationBinding(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	client, err := model.GetClientById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	var req struct {
		ActivationCode string `json:"activationCode"`
	}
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

	if err := model.AddClientActivation(client.SoftwareId, req.ActivationCode); err != nil {
		common.ApiError(c, err)
		return
	}

	// Recalculate and update client status
	if err := model.UpdateClientStatusBySoftwareId(client.SoftwareId); err != nil {
		common.ApiError(c, err)
		return
	}

	common.ApiSuccess(c, nil)
}
