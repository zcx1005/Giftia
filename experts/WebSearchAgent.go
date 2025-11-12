package experts

import (
	"Giftia/tools"
	"context"
	"fmt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// WebSearchWrapper 实现tool.InvokableTool接口
type WebSearchWrapper struct {
	seacrhTool *tools.SearchTool
}

func NewWebSearchWrapper(engine *tools.SearchTool) tool.InvokableTool {
	return &WebSearchWrapper{seacrhTool: engine}
}

func (w *WebSearchWrapper) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "WebSearchTool",
		Desc: "search in a search engine",
		ParamsOneOf: schema.NewParamsOneOfByParams(
			map[string]*schema.ParameterInfo{},
		),
	}, nil
}

// 实现agent调用方法
func (w *WebSearchWrapper) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	// ReAct模式下argumentJSON就是LLM查询的字符串
	query := argumentsInJSON

	results, err := w.seacrhTool.Search(query)
	if err != nil {
		return "", err
	}
	if len(results) == 0 {
		return "没有找到相关搜索结果", nil
	}

	// 把 []SearchResult 转换成 LLM 能看懂的字符串
	// 不直接返回 JSON，而是返回一个格式化的、对 LLM 友好的字符串
	// 为了不让 Observation (观察结果) 太长而撑爆 LLM 的上下文
	// 这里只返回前 3 个结果
	maxResults := 3
	if len(results) < maxResults {
		maxResults = len(results)
	}

	var resultString string
	for i, res := range results[:maxResults] {
		resultString += fmt.Sprintf("--- 结果 %d ---\nTitle: %s\nSnippet: %s\nLink: %s\n\n", i+1, res.Title, res.Snippet, res.Link)
	}

	// 把这个格式化后的字符串作为 "Observation" 返回给 ReAct 循环
	return resultString, nil
}
