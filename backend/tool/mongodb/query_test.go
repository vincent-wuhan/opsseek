package mongodb

import (
	"context"
	"testing"
)

func TestQueryRejectsJavaScriptBeforeConnecting(t *testing.T) {
	for _, filter := range []map[string]any{{"$where": "function(){return true}"}, {"$expr": map[string]any{"$function": map[string]any{"body": "x"}}}} {
		_, err := Query(context.Background(), ConnectionInput{}, QueryInput{Collection: "orders", Filter: filter})
		if err == nil || err.Error() != "query must not execute scripts or write data" {
			t.Fatalf("query not stopped before connection: %v", err)
		}
	}
}
