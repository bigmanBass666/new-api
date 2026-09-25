package model

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 回归测试：multi-key 渠道创建任务后必须保存在提交路径实际选中的 key，
// 保证轮询端（task_polling / jsplugin adaptor）能用同一凭据查询。
// 上游参考：https://github.com/QuantumNous/new-api/pull/6870
func TestInitTaskPreservesSelectedKeyForPolling(t *testing.T) {
	tests := []struct {
		name        string
		channelType int
		isMultiKey  bool
		wantKey     string
	}{
		{
			name:        "multi-key custom channel keeps the selected key (Agnes-style)",
			channelType: constant.ChannelTypeCustom,
			isMultiKey:  true,
			wantKey:     "selected-key",
		},
		{
			name:        "single-key channel does not persist the channel key",
			channelType: constant.ChannelTypeCustom,
			isMultiKey:  false,
			wantKey:     "",
		},
		{
			name:        "Gemini task keeps its key",
			channelType: constant.ChannelTypeGemini,
			isMultiKey:  false,
			wantKey:     "selected-key",
		},
		{
			name:        "Vertex AI task keeps its key",
			channelType: constant.ChannelTypeVertexAi,
			isMultiKey:  false,
			wantKey:     "selected-key",
		},
		{
			name:        "NewAPI task keeps its key",
			channelType: constant.ChannelTypeNewAPI,
			isMultiKey:  false,
			wantKey:     "selected-key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			relayInfo := &relaycommon.RelayInfo{
				UserId:     1,
				UsingGroup: "default",
				ChannelMeta: &relaycommon.ChannelMeta{
					ChannelId:         2,
					ChannelType:       tt.channelType,
					ChannelIsMultiKey: tt.isMultiKey,
					ApiKey:            "selected-key",
				},
			}

			task := InitTask(constant.TaskPlatform("custom"), relayInfo)

			require.NotNil(t, task)
			assert.Equal(t, tt.wantKey, task.PrivateData.Key)
		})
	}
}