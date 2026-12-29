package knowledge

import (
	"encoding/json"

	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func ToolDefinitions() []llm.ToolDefinition {
	return []llm.ToolDefinition{
		{
			Name:        "list_knowledge",
			Description: "列出年龄适用的已发布科学资料。",
			Parameters:  json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
		},
		{
			Name:        "search_knowledge",
			Description: "以中文关键词或英文词搜索年龄适用的已发布科学资料。",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","maxLength":160}},"required":["query"],"additionalProperties":false}`),
		},
		{
			Name:        "read_knowledge",
			Description: "按检索返回的资料 ID 读取正文、来源和适用限制。",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","maxLength":80}},"required":["id"],"additionalProperties":false}`),
		},
	}
}
