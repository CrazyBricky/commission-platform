package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/crizybrick/commission-platform/internal/testutil"
)

// TestAntiBrushProtection tests the anti-brush protection logic
func TestAntiBrushProtection(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// Create test users
	artistUID := int64(2603120001)
	clientUID := int64(2603120002)
	artistEmail := "artist@test.com"
	clientEmail := "client@test.com"

	_, err := testutil.CreateTestUser(db, artistUID, models.UserRoleArtist, artistEmail)
	assert.NoError(t, err, "Failed to create artist")

	_, err = testutil.CreateTestUser(db, clientUID, models.UserRoleClient, clientEmail)
	assert.NoError(t, err, "Failed to create client")

	// Generate client token
	clientToken := jwt.GenerateTestToken(clientUID, models.UserRoleClient)

	// First order - should succeed
	firstOrderReq := `{
		"artist_id": 2603120001,
		"order_type": "头像约稿",
		"title": "测试订单1",
		"description": "这是一个测试订单，需要至少20个字符的描述"
	}`

	w := testutil.MakeRequest(router, "POST", "/api/v1/commissions", firstOrderReq, clientToken)
	assert.Equal(t, http.StatusOK, w.Code, "First order should succeed, response: "+w.Body.String())

	var apiResp struct {
		Code    int                          `json:"code"`
		Message string                       `json:"message"`
		Data    dto.SubmitCommissionResponse `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &apiResp)
	assert.NoError(t, err, "Failed to parse response")
	assert.Equal(t, 0, apiResp.Code, "Business code should be 0 for success")
	assert.NotEmpty(t, apiResp.Data.OrderNo, "Order number should not be empty")
	assert.Equal(t, models.OrderStatusSubmitted, apiResp.Data.Status, "Order status should be SUBMITTED")

	firstResp := apiResp.Data
	t.Logf("First order succeeded, order number: %s", firstResp.OrderNo)

	// Second order - should be blocked
	secondOrderReq := `{
		"artist_id": 2603120001,
		"order_type": "头像约稿",
		"title": "测试订单2",
		"description": "这是另一个测试订单，同样需要足够长的描述"
	}`

	w2 := testutil.MakeRequest(router, "POST", "/api/v1/commissions", secondOrderReq, clientToken)
	assert.True(t, w2.Code == 429 || w2.Code == http.StatusBadRequest,
		"Second order should be blocked, status code: %d", w2.Code)

	respBody := w2.Body.String()
	assert.True(t,
		strings.Contains(respBody, "进行中") || strings.Contains(respBody, "重复提交"),
		"Error message should indicate ongoing order, actual response: %s", respBody)

	t.Logf("Second order correctly blocked, response: %s", respBody)
}
