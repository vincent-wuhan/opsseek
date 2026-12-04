package resource

import (
	"context"
	"strings"
	"testing"

	"opsseek/backend/authorization"
)

func TestUpdateResourceTracksContextActor(t *testing.T) {
	for _, actor := range []string{"", "user-id"} {
		ctx := authorization.WithResourceFilter(context.Background(), authorization.ResourceFilter{SubjectID: actor, ScopeIDs: []string{"scope"}})
		name := "changed"
		query, args, err := resourceUpdateStatement(ctx, "resource", UpdateInput{Name: &name})
		if err != nil || len(args) < 3 || args[1] != actor || args[2] != name {
			t.Fatalf("update args=%+v error=%v", args, err)
		}
		for _, expected := range []string{"updated_at = now()", "updated_by = NULLIF($2,'')::uuid", "SELECT display_name FROM users", "'系统'", "name = $3", "scope_id"} {
			if !strings.Contains(query, expected) {
				t.Fatalf("query missing %q: %s", expected, query)
			}
		}
	}
}
