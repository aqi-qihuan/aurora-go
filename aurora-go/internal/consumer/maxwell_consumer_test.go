package consumer

import (
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestMaxwellRetryCount(t *testing.T) {
	tests := []struct {
		name    string
		headers amqp.Table
		want    int
	}{
		{"空 Headers", nil, 0},
		{"无重试键", amqp.Table{"other": "x"}, 0},
		{"int32 计数", amqp.Table{maxwellRetryHeader: int32(3)}, 3},
		{"int64 计数", amqp.Table{maxwellRetryHeader: int64(4)}, 4},
		{"字符串计数", amqp.Table{maxwellRetryHeader: "5"}, 5},
		{"非法字符串回退0", amqp.Table{maxwellRetryHeader: "bad"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxwellRetryCount(tt.headers); got != tt.want {
				t.Errorf("maxwellRetryCount() = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestMaxwellRetryHeaders(t *testing.T) {
	origin := amqp.Table{"keep": "v1", maxwellRetryHeader: int32(1)}
	next := maxwellRetryHeaders(origin, 2)
	if next[maxwellRetryHeader] != int32(2) {
		t.Errorf("重试计数未更新: %v", next[maxwellRetryHeader])
	}
	if next["keep"] != "v1" {
		t.Errorf("原有 Header 丢失: %v", next)
	}
	if origin[maxwellRetryHeader] != int32(1) {
		t.Errorf("不应修改原 Headers: %v", origin)
	}
}
