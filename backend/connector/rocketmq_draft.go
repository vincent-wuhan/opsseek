package connector

import (
	"context"
	"fmt"
	"time"

	rmq "opsseek/backend/tool/rocketmq"
)

type RocketMQDraftInput struct{ rmq.ConnectionInput }
type RocketMQDraftCheck struct {
	Status, Message string
	LatencyMS       int64 `json:"latency_ms"`
}

func (s *Service) TestRocketMQDraft(ctx context.Context, input RocketMQDraftInput) (RocketMQDraftCheck, error) {
	started := time.Now()
	check := RocketMQDraftCheck{Status: "failed"}
	out, err := rmq.Health(ctx, input.ConnectionInput)
	check.LatencyMS = time.Since(started).Milliseconds()
	if err != nil {
		check.Message = fmt.Sprintf("RocketMQ 连接测试失败：%s", err)
		return check, nil
	}
	check.Status = "succeeded"
	check.Message = fmt.Sprintf("RocketMQ 连接测试通过（%d 个 NameServer，%d 个 Topic）", out.NameServerCount, out.TopicCount)
	return check, nil
}
