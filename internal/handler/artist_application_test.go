package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/crizybrick/commission-platform/internal/testutil"
)

// TestSubmitArtistApplication 测试普通用户提交画师入驻申请
func TestSubmitArtistApplication(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 1. 创建一个普通用户
	userUID := int64(2603123001)
	userEmail := "artist_applicant@test.com"
	_, err := testutil.CreateTestUser(db, userUID, models.UserRoleClient, userEmail)
	assert.NoError(t, err, "创建普通用户失败")

	// 验证初始状态是 UNAPPLIED
	var user models.User
	db.First(&user, "uid = ?", userUID)
	assert.Equal(t, models.ArtistStatusUnapplied, user.ArtistStatus, "初始状态应为 UNAPPLIED")

	// 2. 生成用户的 Token
	userToken := jwt.GenerateTestToken(userUID, models.UserRoleClient)

	// 3. 提交画师入驻申请
	applicationReq := `{
		"portfolio_urls": [
			"https://example.com/work1.jpg",
			"https://example.com/work2.jpg"
		],
		"application_reason": "我有多年的绘画经验，擅长日系风格，希望能成为平台的认证画师，为客户提供优质的约稿服务。"
	}`

	w := testutil.MakeRequest(router, "POST", "/api/v1/me/artist-application", applicationReq, userToken)
	assert.Equal(t, http.StatusOK, w.Code, "提交申请应该成功，响应: "+w.Body.String())

	// 解析响应
	var apiResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &apiResp)
	assert.NoError(t, err, "解析响应失败")
	assert.Equal(t, 0, apiResp.Code, "业务状态码应为0表示成功")

	t.Logf("画师入驻申请提交成功: %s", apiResp.Message)

	// 4. 断言：查询数据库，用户状态变为 PENDING
	db.First(&user, "uid = ?", userUID)
	assert.Equal(t, models.ArtistStatusPending, user.ArtistStatus, "申请后状态应为 PENDING")
	assert.NotEmpty(t, user.PortfolioURLs, "作品集链接不应为空")
	assert.NotEmpty(t, user.ApplicationReason, "申请理由不应为空")

	t.Logf("用户 %d 的 artist_status 成功变为 PENDING", userUID)

	// 5. 边界测试：重复提交应该失败
	w2 := testutil.MakeRequest(router, "POST", "/api/v1/me/artist-application", applicationReq, userToken)
	assert.Equal(t, http.StatusConflict, w2.Code, "重复提交应该返回 409")

	var errorResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	err = json.Unmarshal(w2.Body.Bytes(), &errorResp)
	assert.NoError(t, err)
	assert.Contains(t, errorResp.Message, "审核中", "错误信息应提示申请正在审核中")

	t.Logf("重复提交被正确拦截: %s", errorResp.Message)
}

// TestAdminApproveArtistApplication 测试管理员审批并提拔画师
func TestAdminApproveArtistApplication(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 1. 创建管理员账号
	adminUID := int64(2603129999)
	adminEmail := "admin@test.com"
	_, err := testutil.CreateTestUser(db, adminUID, models.UserRoleAdmin, adminEmail)
	assert.NoError(t, err, "创建管理员失败")

	// 2. 创建一个状态为 PENDING 的普通用户（模拟已提交申请）
	applicantUID := int64(2603123002)
	applicantEmail := "pending_artist@test.com"
	applicant := &models.User{
		UID:               applicantUID,
		Role:              models.UserRoleClient,
		Email:             &applicantEmail,
		Nickname:          "PendingArtist",
		IsActive:          true,
		ArtistStatus:      models.ArtistStatusPending,
		PortfolioURLs:     `["https://example.com/work1.jpg"]`,
		ApplicationReason: "我想成为画师",
	}
	err = db.Create(applicant).Error
	assert.NoError(t, err, "创建申请者失败")

	t.Logf("创建申请者成功，初始状态: %s, 角色: %s", applicant.ArtistStatus, applicant.Role)

	// 3. 生成管理员的 Token
	adminToken := jwt.GenerateTestToken(adminUID, models.UserRoleAdmin)

	// 4. 管理员审批通过
	approveReq := `{"action": "APPROVE"}`
	url := fmt.Sprintf("/api/v1/admin/artist-applications/%d", applicantUID)

	w := testutil.MakeRequest(router, "PATCH", url, approveReq, adminToken)
	assert.Equal(t, http.StatusOK, w.Code, "审批应该成功，响应: "+w.Body.String())

	// 解析响应
	var apiResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &apiResp)
	assert.NoError(t, err, "解析响应失败")
	assert.Equal(t, 0, apiResp.Code, "业务状态码应为0表示成功")

	t.Logf("管理员审批成功: %s", apiResp.Message)

	// 5. 断言核心业务逻辑：查询数据库验证状态变更
	var updatedUser models.User
	db.First(&updatedUser, "uid = ?", applicantUID)

	// 关键断言：artist_status 变为 APPROVED
	assert.Equal(t, models.ArtistStatusApproved, updatedUser.ArtistStatus,
		"审批通过后 artist_status 应为 APPROVED")

	// 最关键断言：role 变为 ARTIST
	assert.Equal(t, models.UserRoleArtist, updatedUser.Role,
		"审批通过后 role 应为 ARTIST")

	t.Logf("申请者状态更新成功: artist_status=%s, role=%s", updatedUser.ArtistStatus, updatedUser.Role)
}

// TestAdminRejectArtistApplication 测试管理员拒绝画师申请
func TestAdminRejectArtistApplication(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 1. 创建管理员
	adminUID := int64(2603129998)
	_, _ = testutil.CreateTestUser(db, adminUID, models.UserRoleAdmin, "admin2@test.com")

	// 2. 创建 PENDING 状态的申请者
	applicantUID := int64(2603123003)
	applicantEmail := "rejected_artist@test.com"
	applicant := &models.User{
		UID:               applicantUID,
		Role:              models.UserRoleClient,
		Email:             &applicantEmail,
		Nickname:          "RejectedArtist",
		IsActive:          true,
		ArtistStatus:      models.ArtistStatusPending,
		PortfolioURLs:     `["https://example.com/work.jpg"]`,
		ApplicationReason: "申请成为画师",
	}
	db.Create(applicant)

	// 3. 管理员拒绝申请
	adminToken := jwt.GenerateTestToken(adminUID, models.UserRoleAdmin)
	rejectReq := `{"action": "REJECT", "reject_reason": "作品集质量不符合要求，请提升后再申请"}`
	url := fmt.Sprintf("/api/v1/admin/artist-applications/%d", applicantUID)

	w := testutil.MakeRequest(router, "PATCH", url, rejectReq, adminToken)
	assert.Equal(t, http.StatusOK, w.Code, "拒绝申请应该成功")

	// 4. 验证状态
	var updatedUser models.User
	db.First(&updatedUser, "uid = ?", applicantUID)
	assert.Equal(t, models.ArtistStatusRejected, updatedUser.ArtistStatus,
		"拒绝后 artist_status 应为 REJECTED")
	assert.Equal(t, models.UserRoleClient, updatedUser.Role,
		"拒绝后 role 应保持为 CLIENT，不应改变")
	assert.Contains(t, updatedUser.RejectReason, "作品集质量", "应保存拒绝理由")

	t.Logf("申请被拒绝，状态: %s, 角色: %s, 理由: %s",
		updatedUser.ArtistStatus, updatedUser.Role, updatedUser.RejectReason)
}
