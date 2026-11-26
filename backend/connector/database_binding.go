package connector

import (
	"context"
	"opsseek/backend/engine"
)

func databaseScopedTools(add engineToolAdder, target, binding map[string]any) engineToolAdder {
	return func(name string, invoke func(context.Context, map[string]any) (engine.ToolResult, error)) {
		add(name, func(ctx context.Context, args map[string]any) (engine.ToolResult, error) {
			result, err := invoke(ctx, args)
			result.Scope = map[string]any{"connection_target": target, "schema": args["schema"], "application_binding": binding, "authentication": "resource diagnostic credentials", "application_attribution": "not_filtered; tool-defined database or instance scope may include other applications"}
			return result, err
		})
	}
}
