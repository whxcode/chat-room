package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// 定义内部数据结构，外部不需要关心
type userInfo struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	CreateAt int64  `json:"create_at"`
}

// 对外暴露的唯一入口函数
// 你的测试代码只需要调用这个函数即可
func ProcessRequest(userID string) ([]byte, error) {
	// 模拟 Frame 1 & 2 & 3 (Handler -> Router -> Auth)
	// 在真实项目中这里通常是 http.HandlerFunc 和中间件，这里简化为内部调用
	if userID == "" {
		return nil, fmt.Errorf("auth failed: empty user id")
	}

	// 鉴权模拟：给用户 ID 加点前缀当作 token 校验
	validID := strings.TrimSpace(userID)

	// 进入 Frame 5: Service 业务逻辑
	return serviceLayer(validID)
}

// ==========================================
// 以下全是内部实现，你不需要关心
// ==========================================

// Frame 5: Service 业务逻辑计算
func serviceLayer(userID string) ([]byte, error) {
	// 模拟业务计算（消耗一点 CPU）
	time.Sleep(100 * time.Microsecond) // 模拟非常短的网络或处理延迟

	// 调用 Frame 4: Repository
	data, err := repositoryLayer(userID)
	if err != nil {
		return nil, err
	}

	// 业务逻辑加工
	data.Status = "active"
	if len(data.Name) > 5 {
		data.Name = data.Name[:5] + "..."
	}

	// 调用 Frame 6: JSON Marshal
	return jsonMarshalLayer(data)
}

// Frame 4: Repository 参数拼装
func repositoryLayer(userID string) (*userInfo, error) {
	// 模拟参数拼装和查库
	// 真实情况下这里会是 db.QueryRow("SELECT ... WHERE id = ?", userID)

	// 模拟查库数据
	return &userInfo{
		ID:       10086,
		Name:     "MockUserFromDB_" + userID,
		CreateAt: time.Now().Unix(),
	}, nil
}

// Frame 6: JSON Marshal / 响应序列化
func jsonMarshalLayer(data *userInfo) ([]byte, error) {
	// 模拟响应序列化
	// 真实情况下这里可能还会包含统一的响应体包装，比如 {"code": 200, "data": {...}}

	resp := map[string]interface{}{
		"code": 200,
		"msg":  "success",
		"data": data,
	}

	return json.Marshal(resp)
}
