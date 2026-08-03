package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/crizybrick/commission-platform/internal/testutil"
)

// TestDeliverableWatermarkProtection 测试防白嫖：未付款客户只能看到水印图
func TestDeliverableWatermarkProtection(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 1. 创建画师和客户
	artistUID := int64(2603124001)
	clientUID := int64(2603124002)
	_, _ = testutil.CreateTestUser(db, artistUID, models.UserRoleArtist, "artist@test.com")
	_, _ = testutil.CreateTestUser(db, clientUID, models.UserRoleClient, "client@test.com")

	// 2. 创建订单（状态为 QUOTED，未付款）
	orderNo := "CO-20260313-test01"
	order := &models.CommissionOrder{
		OrderNo:       orderNo,
		ClientID:      clientUID,
		ArtistID:      artistUID,
		Status:        models.OrderStatusQuoted,   // 未付款状态
		PaymentStatus: models.PaymentStatusUnpaid, // 未支付
		OrderType:     "头像约稿",
		Title:         "测试订单-未付款",
		Description:   "这是一个测试交付物防白嫖的订单",
		FinalPrice:    10000,
	}
	err := db.Create(order).Error
	assert.NoError(t, err, "创建订单失败")

	// 3. 模拟画师上传交付物（直接创建数据库记录，跳过文件上传）
	deliverable := &models.Deliverable{
		OrderID:      orderNo,
		ArtistUID:    artistUID,
		Stage:        models.DeliverableStageFinal,
		OriginalURL:  "/uploads/originals/test_original.jpg",
		WatermarkURL: "/uploads/watermarks/test_watermark.jpg",
		Status:       models.DeliverableStatusPending,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err = db.Create(deliverable).Error
	assert.NoError(t, err, "创建交付物记录失败")
	t.Logf("交付物创建成功，ID: %d", deliverable.ID)

	// 4. 客户（老板）携带 Token 查看交付物列表
	clientToken := jwt.GenerateTestToken(clientUID, models.UserRoleClient)
	url := fmt.Sprintf("/api/v1/orders/%s/deliverables", orderNo)

	w := testutil.MakeRequest(router, "GET", url, "", clientToken)
	assert.Equal(t, http.StatusOK, w.Code, "查看交付物应该成功，响应: "+w.Body.String())

	// 解析响应
	var apiResp struct {
		Code    int                         `json:"code"`
		Message string                      `json:"message"`
		Data    dto.GetDeliverablesResponse `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &apiResp)
	assert.NoError(t, err, "解析响应失败")
	assert.Equal(t, 0, apiResp.Code, "业务状态码应为0表示成功")

	// 5. 核心风控断言：未付款时，客户只能看到水印图，原图必须为空！
	assert.Equal(t, 1, len(apiResp.Data.Deliverables), "应该返回1个交付物")

	deliverableItem := apiResp.Data.Deliverables[0]
	assert.NotEmpty(t, deliverableItem.WatermarkURL, "水印图 URL 必须有值")
	assert.Equal(t, "/uploads/watermarks/test_watermark.jpg", deliverableItem.WatermarkURL)

	// 核心风控断言：original_url 必须为空字符串（防白嫖）
	assert.Empty(t, deliverableItem.OriginalURL, "【风控失败】未付款时 original_url 必须为空！")

	t.Logf("✓ 风控生效：客户未付款，只能看到水印图，original_url 已被隐藏")
	t.Logf("  - WatermarkURL: %s", deliverableItem.WatermarkURL)
	t.Logf("  - OriginalURL: '%s' (已隐藏)", deliverableItem.OriginalURL)
}

// TestDeliverableUnlockAfterPayment 测试付款后成功解锁原图
func TestDeliverableUnlockAfterPayment(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 1. 创建画师和客户
	artistUID := int64(2603124003)
	clientUID := int64(2603124004)
	_, _ = testutil.CreateTestUser(db, artistUID, models.UserRoleArtist, "artist2@test.com")
	_, _ = testutil.CreateTestUser(db, clientUID, models.UserRoleClient, "client2@test.com")

	// 2. 创建订单（状态为 QUOTED，未付款）
	orderNo := "CO-20260313-test02"
	order := &models.CommissionOrder{
		OrderNo:       orderNo,
		ClientID:      clientUID,
		ArtistID:      artistUID,
		Status:        models.OrderStatusQuoted,
		PaymentStatus: models.PaymentStatusUnpaid,
		OrderType:     "头像约稿",
		Title:         "测试订单-将付款",
		Description:   "这是一个测试付款后解锁原图的订单",
		FinalPrice:    20000,
	}
	db.Create(order)

	// 3. 创建交付物
	deliverable := &models.Deliverable{
		OrderID:      orderNo,
		ArtistUID:    artistUID,
		Stage:        models.DeliverableStageFinal,
		OriginalURL:  "/uploads/originals/paid_original.jpg",
		WatermarkURL: "/uploads/watermarks/paid_watermark.jpg",
		Status:       models.DeliverableStatusPending,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	db.Create(deliverable)

	clientToken := jwt.GenerateTestToken(clientUID, models.UserRoleClient)
	url := fmt.Sprintf("/api/v1/orders/%s/deliverables", orderNo)

	// 4. 先验证未付款时看不到原图
	w1 := testutil.MakeRequest(router, "GET", url, "", clientToken)
	var resp1 struct {
		Code int                         `json:"code"`
		Data dto.GetDeliverablesResponse `json:"data"`
	}
	json.Unmarshal(w1.Body.Bytes(), &resp1)
	assert.Empty(t, resp1.Data.Deliverables[0].OriginalURL, "未付款时原图应被隐藏")
	t.Logf("付款前：original_url 被隐藏 ✓")

	// 5. 更新订单为已付款状态（模拟支付完成）
	order.PaymentStatus = models.PaymentStatusPaid
	order.Status = models.OrderStatusCompleted
	db.Save(order)
	t.Logf("订单状态更新为已付款: PaymentStatus=%s, Status=%s", order.PaymentStatus, order.Status)

	// 6. 客户再次查看交付物列表
	w2 := testutil.MakeRequest(router, "GET", url, "", clientToken)
	assert.Equal(t, http.StatusOK, w2.Code, "查看交付物应该成功")

	var apiResp2 struct {
		Code    int                         `json:"code"`
		Message string                      `json:"message"`
		Data    dto.GetDeliverablesResponse `json:"data"`
	}
	json.Unmarshal(w2.Body.Bytes(), &apiResp2)

	// 7. 核心断言：付款后，original_url 必须有值（成功解锁！）
	deliverableItem := apiResp2.Data.Deliverables[0]
	assert.NotEmpty(t, deliverableItem.OriginalURL, "【解锁失败】付款后 original_url 必须有值！")
	assert.Equal(t, fmt.Sprintf("/api/v1/deliverables/%d/original", deliverable.ID), deliverableItem.OriginalURL)
	assert.NotEmpty(t, deliverableItem.WatermarkURL, "水印图 URL 也应该有值")

	t.Logf("✓ 解锁成功：客户已付款，可以看到高清原图！")
	t.Logf("  - WatermarkURL: %s", deliverableItem.WatermarkURL)
	t.Logf("  - OriginalURL: %s (已解锁)", deliverableItem.OriginalURL)
}

// TestDeliverableArtistCanAlwaysSeeOriginal 测试画师始终能看到原图
func TestDeliverableArtistCanAlwaysSeeOriginal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 1. 创建画师和客户
	artistUID := int64(2603124005)
	clientUID := int64(2603124006)
	_, _ = testutil.CreateTestUser(db, artistUID, models.UserRoleArtist, "artist3@test.com")
	_, _ = testutil.CreateTestUser(db, clientUID, models.UserRoleClient, "client3@test.com")

	// 2. 创建未付款订单
	orderNo := "CO-20260313-test03"
	order := &models.CommissionOrder{
		OrderNo:       orderNo,
		ClientID:      clientUID,
		ArtistID:      artistUID,
		Status:        models.OrderStatusQuoted,
		PaymentStatus: models.PaymentStatusUnpaid,
		OrderType:     "头像约稿",
		Title:         "测试订单-画师视角",
		FinalPrice:    30000,
	}
	db.Create(order)

	// 3. 创建交付物
	deliverable := &models.Deliverable{
		OrderID:      orderNo,
		ArtistUID:    artistUID,
		Stage:        models.DeliverableStageDraft,
		OriginalURL:  "/uploads/originals/artist_original.jpg",
		WatermarkURL: "/uploads/watermarks/artist_watermark.jpg",
		Status:       models.DeliverableStatusPending,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	db.Create(deliverable)

	// 4. 画师查看自己的交付物
	artistToken := jwt.GenerateTestToken(artistUID, models.UserRoleArtist)
	url := fmt.Sprintf("/api/v1/orders/%s/deliverables", orderNo)

	w := testutil.MakeRequest(router, "GET", url, "", artistToken)
	assert.Equal(t, http.StatusOK, w.Code)

	var apiResp struct {
		Code    int                         `json:"code"`
		Message string                      `json:"message"`
		Data    dto.GetDeliverablesResponse `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &apiResp)

	// 5. 断言：画师始终能看到原图（即使订单未付款）
	deliverableItem := apiResp.Data.Deliverables[0]
	assert.NotEmpty(t, deliverableItem.OriginalURL, "画师应该始终能看到原图")
	assert.Equal(t, fmt.Sprintf("/api/v1/deliverables/%d/original", deliverable.ID), deliverableItem.OriginalURL)

	t.Logf("✓ 画师权限正常：即使订单未付款，画师也能看到原图")
}
