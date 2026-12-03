package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"tjxt/app/aigc/agents"

	"github.com/google/uuid"
)

// FetchCard 从远程 Agent 的 /.well-known/agent-card.json 获取名片。
func FetchCard(ctx context.Context, baseURL string) (*agents.AgentCard, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/.well-known/agent-card.json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agent card HTTP %d", resp.StatusCode)
	}
	var card agents.AgentCard
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, err
	}
	return &card, nil
}

// CallA2A 通过标准 A2A JSON-RPC(message/send) 直接请求已注册的 Agent URL，返回最终文本。
func CallA2A(ctx context.Context, baseURL, text string, userID int64) (string, error) {
	msg := agents.Message{
		Role:      "user",
		Parts:     []agents.Part{{Kind: "text", Text: text}},
		MessageID: uuid.NewString(),
	}
	if userID > 0 {
		msg.Metadata = map[string]any{"userId": userID}
	}
	rpcReq := agents.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      uuid.NewString(),
		Method:  "message/send",
		Params:  agents.JSONRPCParams{Message: msg},
	}
	body, _ := json.Marshal(rpcReq)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var rpcResp agents.JSONRPCResponse
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return "", err
	}
	if rpcResp.Error != nil {
		return "", fmt.Errorf("远程 Agent 失败: %s", rpcResp.Error.Message)
	}
	if rpcResp.Result == nil {
		return "", fmt.Errorf("远程 Agent 返回空结果")
	}
	return extractTaskText(rpcResp.Result), nil
}

func extractTaskText(task *agents.Task) string {
	var texts []string
	for _, art := range task.Artifacts {
		for _, p := range art.Parts {
			if p.Text != "" {
				texts = append(texts, p.Text)
			}
		}
	}
	if len(texts) == 0 && task.Status.Message != nil {
		for _, p := range task.Status.Message.Parts {
			if p.Text != "" {
				texts = append(texts, p.Text)
			}
		}
	}
	return strings.Join(texts, "\n")
}
