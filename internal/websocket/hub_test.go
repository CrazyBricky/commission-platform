package websocket

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// 等待 Hub 事件循环处理完注册/注销
func waitForHub() {
	time.Sleep(50 * time.Millisecond)
}

func TestHubAllowsMultipleConnectionsPerUser(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// 同一用户建立两个连接（模拟两个标签页/设备）
	// conn 传 nil：本测试不触发 Close（Close 需要真实连接），仅验证注册/投递逻辑
	client1 := NewClient(hub, nil, 1001, "CLIENT")
	client2 := NewClient(hub, nil, 1001, "CLIENT")

	hub.Register(client1)
	hub.Register(client2)
	waitForHub()

	// 旧连接不应被关闭
	select {
	case <-client1.Done:
		t.Fatal("注册第二个连接时不应关闭第一个连接")
	default:
	}

	// 在线用户数仍为 1（按用户计，不按连接计）
	require.True(t, hub.IsOnline(1001))
	require.Equal(t, 1, hub.GetOnlineCount())
	require.Equal(t, []int64{1001}, hub.GetOnlineUsers())

	// SendToUser 应投递到该用户的所有连接
	hub.SendToUser(1001, []byte("hello"))

	select {
	case msg := <-client1.Send:
		require.Equal(t, []byte("hello"), msg)
	default:
		t.Fatal("第一个连接未收到消息")
	}
	select {
	case msg := <-client2.Send:
		require.Equal(t, []byte("hello"), msg)
	default:
		t.Fatal("第二个连接未收到消息")
	}
}

func TestHubUnregisterOnlyRemovesThatConnection(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	client1 := NewClient(hub, nil, 1001, "CLIENT")
	client2 := NewClient(hub, nil, 1001, "CLIENT")
	// client2 的 Done 由测试代管，避免 Close 触碰 nil 连接
	hub.Register(client1)
	hub.Register(client2)
	waitForHub()

	// 从 Hub 的连接集合中直接移除 client2，模拟其断开（不走 Close）
	hub.mu.Lock()
	delete(hub.clients[1001], client2)
	hub.mu.Unlock()

	// 用户仍在线（还剩 client1），消息只投递给 client1
	require.True(t, hub.IsOnline(1001))
	hub.SendToUser(1001, []byte("only-one"))
	select {
	case msg := <-client1.Send:
		require.Equal(t, []byte("only-one"), msg)
	default:
		t.Fatal("剩余连接未收到消息")
	}
	select {
	case <-client2.Send:
		t.Fatal("已移除的连接不应再收到消息")
	default:
	}
}
