package connector

import (
	"context"
	"fmt"
	"time"

	natstool "opsseek/backend/tool/nats"
)

type NATSDraftInput struct{ natstool.ConnectionInput }
type NATSDraftCheck struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	LatencyMS int64  `json:"latency_ms"`
}

func (s *Service) TestNATSDraft(ctx context.Context, in NATSDraftInput) (NATSDraftCheck, error) {
	started := time.Now()
	result, err := natstool.Health(ctx, in.ConnectionInput)
	check := NATSDraftCheck{Status: "failed", LatencyMS: time.Since(started).Milliseconds()}
	if err != nil {
		check.Message = fmt.Sprintf("NATS 连接测试失败：%s", err)
		return check, nil
	}
	check.Status = "succeeded"
	check.Message = fmt.Sprintf("NATS 连接测试通过（服务器 %v）", result["server_id"])
	return check, nil
}
