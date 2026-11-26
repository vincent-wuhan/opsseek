package tongrds

import "testing"

func TestToolsMatchRedisReadOnlySurface(t *testing.T) {
	if got := ListTools(); len(got) != 7 || got[0].Name != "tongrds_health" || got[6].Name != "tongrds_query" {
		t.Fatalf("tools = %#v", got)
	}
	schema := InputSchema(nil)
	if schema["additionalProperties"] != false {
		t.Fatal("schema allows arbitrary connection properties")
	}
}
