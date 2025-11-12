package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type SearchTool struct {
}

type SearchResult struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet"`
}

func GetSearchTool() *SearchTool {
	return &SearchTool{}
}

func (searchTool *SearchTool) Search(query string) ([]SearchResult, error) {
	apiKey := os.Getenv("SEARCHTOOL_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("SEARCHTOOL_API_KEY环境变量未设置")
	}

	// 1. 准备 HTTP POST 请求
	url := "https://google.serper.dev/search"
	// 注意：使用 Fprintf 或 Sprintf 来安全地格式化 JSON 字符串
	payload := fmt.Sprintf(`{"q": "%s"}`, query)
	req, err := http.NewRequest("POST", url, bytes.NewBufferString(payload))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 2. 设置必要的 Header
	req.Header.Add("X-API-KEY", apiKey)
	req.Header.Add("Content-Type", "application/json")

	// 3. 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回了非 200 状态: %s", resp.Status)
	}

	// 4. 解析 JSON 响应
	// Serper 的响应结构是 {"organic": [ ... ]}
	var apiResponse struct {
		Organic []SearchResult `json:"organic"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, fmt.Errorf("解析 JSON 失败: %w", err)
	}

	return apiResponse.Organic, nil
}
