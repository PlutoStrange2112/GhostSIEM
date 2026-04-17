// Package actions provides all built-in SOAR response actions.
// Each action is a named function registered with the executor.
package actions

import (
	"context"
	"fmt"
)

// ActionFn is the signature every action must implement.
type ActionFn func(ctx context.Context, params map[string]interface{}) (string, error)

// Registry maps action names to their implementations.
type Registry struct {
	actions map[string]ActionFn
}

func NewRegistry() *Registry {
	r := &Registry{actions: make(map[string]ActionFn)}
	r.registerAll()
	return r
}

// Get returns the action function for the given name, or an error if unknown.
func (r *Registry) Get(name string) (ActionFn, error) {
	fn, ok := r.actions[name]
	if !ok {
		return nil, fmt.Errorf("unknown action %q — available: %v", name, r.Names())
	}
	return fn, nil
}

// Register adds or replaces an action by name (allows custom actions).
func (r *Registry) Register(name string, fn ActionFn) {
	r.actions[name] = fn
}

// Names returns a sorted list of all registered action names.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.actions))
	for k := range r.actions {
		names = append(names, k)
	}
	return names
}

func (r *Registry) registerAll() {
	// Notification actions
	r.actions["notify:webhook"]   = WebhookAction
	r.actions["notify:email"]     = EmailAction
	r.actions["notify:log"]       = LogAction

	// Agent response actions
	r.actions["agent:isolate"]    = IsolateAgentAction
	r.actions["agent:kill_process"] = KillProcessAction
	r.actions["agent:run_command"] = RunCommandAction

	// Alert management
	r.actions["alert:update_status"] = UpdateAlertStatusAction
	r.actions["alert:assign"]        = AssignAlertAction
	r.actions["alert:add_tag"]       = AddAlertTagAction

	// Firewall / network
	r.actions["firewall:block_ip"]   = BlockIPAction
	r.actions["firewall:unblock_ip"] = UnblockIPAction

	// Ticket / ITSM
	r.actions["ticket:create"] = CreateTicketAction
}
