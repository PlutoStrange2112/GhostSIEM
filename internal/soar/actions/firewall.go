package actions

import (
	"context"
	"fmt"
	"net"
	"strings"
)

// BlockIPAction adds a CIDR/IP to a deny list.
// In production this calls Cloud Armor or an on-prem firewall API.
//
// Required params:
//   - ip          string — IP address or CIDR to block
//
// Optional params:
//   - reason      string
//   - duration    string — e.g. "24h" (not yet enforced — placeholder for a scheduler)
//   - server_url  string — internal GOSIEM API to push the rule
//   - api_key     string
func BlockIPAction(ctx context.Context, params map[string]interface{}) (string, error) {
	ip, _ := params["ip"].(string)
	if ip == "" {
		return "", fmt.Errorf("firewall:block_ip — 'ip' param is required")
	}
	if err := validateIPOrCIDR(ip); err != nil {
		return "", fmt.Errorf("firewall:block_ip — invalid ip/cidr: %w", err)
	}

	serverURL, _ := params["server_url"].(string)
	apiKey, _    := params["api_key"].(string)

	if serverURL != "" {
		reason, _ := params["reason"].(string)
		_, err := sendAgentCommand(ctx, serverURL, apiKey, "firewall", "block_ip", map[string]interface{}{
			"ip":     ip,
			"reason": reason,
		})
		if err != nil {
			return "", fmt.Errorf("sending block command: %w", err)
		}
	}

	return fmt.Sprintf("IP %s queued for block", ip), nil
}

// UnblockIPAction removes an IP/CIDR from the deny list.
//
// Required params:
//   - ip string
func UnblockIPAction(ctx context.Context, params map[string]interface{}) (string, error) {
	ip, _ := params["ip"].(string)
	if ip == "" {
		return "", fmt.Errorf("firewall:unblock_ip — 'ip' param is required")
	}
	if err := validateIPOrCIDR(ip); err != nil {
		return "", fmt.Errorf("firewall:unblock_ip — invalid ip/cidr: %w", err)
	}

	serverURL, _ := params["server_url"].(string)
	apiKey, _    := params["api_key"].(string)

	if serverURL != "" {
		_, err := sendAgentCommand(ctx, serverURL, apiKey, "firewall", "unblock_ip", map[string]interface{}{"ip": ip})
		if err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("IP %s unblocked", ip), nil
}

func validateIPOrCIDR(s string) error {
	if strings.Contains(s, "/") {
		_, _, err := net.ParseCIDR(s)
		return err
	}
	if net.ParseIP(s) == nil {
		return fmt.Errorf("%q is not a valid IP address", s)
	}
	return nil
}
