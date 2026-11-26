package connector

import (
	"context"
	"fmt"

	tt "opsseek/backend/tool/tongrds"
)

type TongRDSDraftInput struct{ tt.ConnectionInput }
type TongRDSDraftCheck struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	LatencyMS int64  `json:"latency_ms"`
}

func (s *Service) TestTongRDSDraft(ctx context.Context, in TongRDSDraftInput) (TongRDSDraftCheck, error) {
	out := TongRDSDraftCheck{Status: "failed"}
	health, err := tt.Health(ctx, in.ConnectionInput)
	if err != nil {
		out.Message = fmt.Sprintf("TongRDS 连接测试失败：%s", err)
		return out, nil
	}
	out.Status, out.LatencyMS = "succeeded", health.LatencyMS
	out.Message = fmt.Sprintf("TongRDS 连接测试通过（%s）", health.Version)
	return out, nil
}
