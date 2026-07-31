package service

import (
	"strconv"
	"testing"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/testutil"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestGenerateUserUIDProducesTenDigits(t *testing.T) {
	db := testutil.SetupTestDB(t)

	uid, err := generateUserUID(db)
	require.NoError(t, err)
	require.Len(t, strconv.FormatInt(uid, 10), 10)
	require.Equal(t, time.Now().Format("060102"), strconv.FormatInt(uid, 10)[:6])
}

func TestGenerateUserUIDReturnsDatabaseErrors(t *testing.T) {
	db := testutil.SetupTestDB(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	startedAt := time.Now()
	_, err = generateUserUID(db)
	require.ErrorContains(t, err, "查询 UID 是否存在失败")
	require.Less(t, time.Since(startedAt), time.Second)
}

func TestLoginByPasswordNormalizesEmailAndEnforcesBlacklist(t *testing.T) {
	db := testutil.SetupTestDB(t)
	user, err := testutil.CreateTestUser(db, 2607231101, models.UserRoleClient, "blocked@example.com")
	require.NoError(t, err)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("secure-password"), bcrypt.MinCost)
	require.NoError(t, err)
	require.NoError(t, db.Model(user).Update("password_hash", string(passwordHash)).Error)

	authService := NewAuthService(db, nil)

	// 邮箱大小写与首尾空白归一化后可正常登录
	response, err := authService.LoginByPassword(&dto.LoginByPasswordRequest{
		Email:    "  BLOCKED@EXAMPLE.COM  ",
		Password: "secure-password",
	})
	require.NoError(t, err)
	require.Equal(t, user.UID, response.User.UID)

	// 邮箱列入黑名单后拒绝登录
	require.NoError(t, testutil.CreateTestBlacklist(db, models.BlacklistTypeEmail, "blocked@example.com"))
	_, err = authService.LoginByPassword(&dto.LoginByPasswordRequest{
		Email:    "blocked@example.com",
		Password: "secure-password",
	})
	require.ErrorContains(t, err, "已被平台限制")
}
