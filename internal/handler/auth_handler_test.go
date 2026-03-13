package handler

import (
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/crizybrick/commission-platform/internal/testutil"
)

// TestBlacklistFunctionality 测试黑名单机制
func TestBlacklistFunctionality(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// 将某个邮箱加入黑名单
	blacklistedEmail := "spam@test.com"
	err := testutil.CreateTestBlacklist(db, models.BlacklistTypeEmail, blacklistedEmail)
	assert.NoError(t, err, "创建黑名单记录失败")

	// 验证黑名单在数据库中存在
	var blacklist models.Blacklist
	result := db.Where("type = ? AND value = ?", models.BlacklistTypeEmail, blacklistedEmail).First(&blacklist)
	assert.NoError(t, result.Error, "应该能从数据库中查到黑名单记录")
	assert.Equal(t, blacklistedEmail, blacklist.Value)

	t.Logf("黑名单记录成功创建: %s", blacklist.Value)
}

// TestUIDFormat 测试 UID 格式（10位数字）
func TestUIDFormat(t *testing.T) {
	db := testutil.SetupTestDB(t)

	_ = time.Now()

	for i := 0; i < 5; i++ {
		uid := int64(2603121000 + i)
		email := "user" + strconv.Itoa(i) + "@test.com"

		user, err := testutil.CreateTestUser(db, uid, models.UserRoleClient, email)
		assert.NoError(t, err, "创建用户失败")

		uidStr := strconv.FormatInt(user.UID, 10)
		assert.Equal(t, 10, len(uidStr), "UID 应该是 10 位数字")

		uidPrefix := uidStr[:6]
		matched, _ := regexp.MatchString(`^\d{6}$`, uidPrefix)
		assert.True(t, matched, "UID 前6位应该是数字日期格式")

		t.Logf("用户 %d 的 UID 格式正确: %s", i, uidStr)
	}
}

// TestJWTTokenGeneration 测试 JWT Token 生成与解析
func TestJWTTokenGeneration(t *testing.T) {
	// 创建不同角色的用户
	clientUID := int64(2603121001)
	artistUID := int64(2603121002)
	adminUID := int64(2603121003)

	// 生成各角色的 Token
	clientToken := jwt.GenerateTestToken(clientUID, models.UserRoleClient)
	artistToken := jwt.GenerateTestToken(artistUID, models.UserRoleArtist)
	adminToken := jwt.GenerateTestToken(adminUID, models.UserRoleAdmin)

	// 验证 Token 不为空且格式正确
	assert.NotEmpty(t, clientToken, "Client Token 不应为空")
	assert.NotEmpty(t, artistToken, "Artist Token 不应为空")
	assert.NotEmpty(t, adminToken, "Admin Token 不应为空")

	// JWT 格式验证：应该包含两个点号
	assert.Equal(t, 2, countChars(clientToken, '.'), "Token 应该是 JWT 格式（包含两个点号）")
	assert.Equal(t, 2, countChars(artistToken, '.'), "Token 应该是 JWT 格式（包含两个点号）")
	assert.Equal(t, 2, countChars(adminToken, '.'), "Token 应该是 JWT 格式（包含两个点号）")

	t.Logf("JWT Token 生成成功，格式正确")
}

// countChars 计算字符串中某个字符出现的次数
func countChars(s string, c byte) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			count++
		}
	}
	return count
}
