package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type deviceAPIResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
}

func setupDevicePublicTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.RedisEnabled = false

	dsn := "file:" + t.Name() + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	model.DB = db
	model.LOG_DB = db

	if err := db.AutoMigrate(&model.User{}, &model.Token{}); err != nil {
		t.Fatalf("failed to migrate test schema: %v", err)
	}

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func decodeDeviceAPIResponse(t *testing.T, recorder *httptest.ResponseRecorder) deviceAPIResponse {
	t.Helper()

	var response deviceAPIResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return response
}

func seedActivationCodeTestData(t *testing.T, db *gorm.DB, activationCode string, remainQuota int, unlimited bool) {
	t.Helper()

	user := &model.User{
		Username: "device-test-user",
		Password: "password123",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Email:    "device-test@example.com",
		Group:    "default",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	token := &model.Token{
		UserId:         user.Id,
		Key:            "device-test-token-key",
		ActivationCode: activationCode,
		Status:         common.TokenStatusEnabled,
		Name:           "device-test-token",
		CreatedTime:    1,
		AccessedTime:   1,
		ExpiredTime:    -1,
		RemainQuota:    remainQuota,
		UnlimitedQuota: unlimited,
		Group:          "default",
	}
	if err := db.Create(token).Error; err != nil {
		t.Fatalf("failed to create token: %v", err)
	}
}

func TestCheckActivationCodeStatusRequiresActivationCode(t *testing.T) {
	setupDevicePublicTestDB(t)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/device/check-activation", nil)

	CheckActivationCodeStatus(ctx)

	response := decodeDeviceAPIResponse(t, recorder)
	if response.Success {
		t.Fatalf("expected request without activation code to fail")
	}
	if response.Message != "Activation code is required" {
		t.Fatalf("unexpected error message: %s", response.Message)
	}
}

func TestCheckActivationCodeStatusReturnsValidity(t *testing.T) {
	db := setupDevicePublicTestDB(t)
	seedActivationCodeTestData(t, db, "valid-code", 100, false)

	t.Run("valid activation code", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/api/device/check-activation?activationCode=valid-code", nil)

		CheckActivationCodeStatus(ctx)

		response := decodeDeviceAPIResponse(t, recorder)
		if !response.Success {
			t.Fatalf("expected success, got failure: %s", response.Message)
		}
		if got, ok := response.Data["valid"].(bool); !ok || !got {
			t.Fatalf("expected valid=true, got %#v", response.Data["valid"])
		}
	})

	t.Run("invalid activation code", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/api/device/check-activation?activationCode=missing-code", nil)

		CheckActivationCodeStatus(ctx)

		response := decodeDeviceAPIResponse(t, recorder)
		if !response.Success {
			t.Fatalf("expected success, got failure: %s", response.Message)
		}
		if got, ok := response.Data["valid"].(bool); !ok || got {
			t.Fatalf("expected valid=false, got %#v", response.Data["valid"])
		}
	})
}
