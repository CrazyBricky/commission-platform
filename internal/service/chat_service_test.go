package service

import (
	"testing"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/testutil"
	"github.com/stretchr/testify/require"
)

// 私信线程双向复用：对方先发起后，反方向再调用必须返回同一线程而非新建
func TestCreateOrGetDMThreadReusesThreadInitiatedByCounterpart(t *testing.T) {
	db := testutil.SetupTestDB(t)
	_, err := testutil.CreateTestUser(db, 2607232001, models.UserRoleArtist, "artist-a@example.com")
	require.NoError(t, err)
	_, err = testutil.CreateTestUser(db, 2607232002, models.UserRoleArtist, "artist-b@example.com")
	require.NoError(t, err)

	chatService := NewChatService(db, nil)

	// A 先发起私信（A 为 client_id，B 为 artist_id）
	thread1, err := chatService.CreateOrGetThread(&dto.CreateOrGetThreadRequest{ArtistID: 2607232002}, 2607232001)
	require.NoError(t, err)
	require.Equal(t, int64(2607232001), thread1.ClientID)
	require.Equal(t, int64(2607232002), thread1.ArtistID)

	// B 反向发起：必须复用同一线程，而不是创建第二条
	thread2, err := chatService.CreateOrGetThread(&dto.CreateOrGetThreadRequest{ArtistID: 2607232001}, 2607232002)
	require.NoError(t, err)
	require.Equal(t, thread1.ThreadID, thread2.ThreadID)

	// 同方向重复调用也复用同一线程
	thread3, err := chatService.CreateOrGetThread(&dto.CreateOrGetThreadRequest{ArtistID: 2607232002}, 2607232001)
	require.NoError(t, err)
	require.Equal(t, thread1.ThreadID, thread3.ThreadID)

	// 数据库中该用户对只有一条私信线程
	var count int64
	require.NoError(t, db.Model(&models.ChatThread{}).Where("order_id = 0").Count(&count).Error)
	require.Equal(t, int64(1), count)
}
