package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// IsolateAgentAction signals a local agent to enter network isolation mode —
// it drops all outbound connections except its beacon to the GOSIEM server.
//
// Required params:
//   - agent_id   string — UUID of the agent to isolate
//   - server_url string — GOSIEM ingest base URL
//   - api_key    string — internal service-to-service API key
func IsolateAgentAction(ctx context.Context, params map[string]interface{}) (string, error) {
	agentID, _   := params["agent_id"].(string)
	serverURL, _ := params["server_url"].(string)
	apiKey, _    := params["api_key"].(string)

	if agentID == "" || serverURL == "" {
		return "", fmt.Errorf("agent:isolate — agent_id and server_url are required")
	}

	return sendAgentCommand(ctx, serverURL, apiKey, agentID, "isolate", nil)
}

// KillProcessAction instructs the agent to terminate a running process by PID or name.
//
// Required params:
//   - agent_id   string
//   - server_url string
//   - api_key    string
//
// One of:
//   - pid        int    — process ID to kill
//   - process_name string — all processes matching this name
func KillProcessAction(ctx context.Context, params map[string]interface{}) (string, error) {
	agentID, _   := params["agent_id"].(string)
	serverURL, _ := params["server_url"].(string)
	apiKey, _    := params["api_key"].(string)

	if agentID == "" || serverURL == "" {
		return "", fmt.Errorf("agent:kill_process — agent_id and server_url are required")
	}

	cmdParams := map[string]interface{}{}
	if pid, ok := params["pid"]; ok {
		cmdParams["pid"] = pid
	}
	if name, ok := params["process_name"]; ok {
		cmdParams["process_name"] = name
	}
	if len(cmdParams) == 0 {
		return "", fmt.Errorf("agent:kill_process — pid or process_name is required")
	}

	return sendAgentCommand(ctx, serverURL, apiKey, agentID, "kill_process", cmdParams)
}

// RunCommandAction executes an approved command on the remote agent.
// Only pre-approved commands are accepted by the agent to prevent abuse.
//
// Required params:
//   - agent_id   string
//   - server_url string
//   - api_key    string
//   - command    string — must be in agent's allowlist
func RunCommandAction(ctx context.Context, params map[string]interface{}) (string, error) {
	agentID, _   := params["agent_id"].(string)
	serverURL, _ := params["server_url"].(string)
	apiKey, _    := params["api_key"].(string)
	command, _   := params["command"].(string)

	if agentID == "" || serverURL == "" || command == "" {
		return "", fmt.Errorf("agent:run_command — agent_id, server_url, and command are required")
	}

	return sendAgentCommand(ctx, serverURL, apiKey, agentID, "run_command", map[string]interface{}{
		"command": command,
		"args":    params["args"],
	})
}

func sendAgentCommand(ctx context.Context, serverURL, apiKey, agentID, action string, cmdParams map[string]interface{}) (string, error) {
	body, err := json.Marshal(map[string]interface{}{
		"agent_id": agentID,
		"action":   action,
		"params":   cmdParams,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		serverURL+"/internal/v1/agents/"+agentID+"/command",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("sending command to agent %s: %w", agentID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("agent command failed: HTTP %d", resp.StatusCode)
	}
	return fmt.Sprintf("command %q sent to agent %s", action, agentID), nil
}
