package executor

import (
	"encoding/json"
	"testing"

	"araneae-go/internal/executor/contracts"
)

func TestTaskEnvCarriesTaskMetadata(t *testing.T) {
	msg := contracts.QueueTaskMessage{RunID: "r", TaskID: "t"}
	if _, ok := taskEnv(msg, "d")["ARANEAE_TASK_METADATA"]; ok {
		t.Fatal("a task without metadata must not get the variable")
	}
	msg.Metadata = map[string]any{"newsline": map[string]any{"url": "https://feed.example/rss?a=1&b=2"}}
	env := taskEnv(msg, "d")
	var got struct {
		Newsline struct{ URL string } `json:"newsline"`
	}
	if err := json.Unmarshal([]byte(env["ARANEAE_TASK_METADATA"]), &got); err != nil {
		t.Fatal(err)
	}
	if got.Newsline.URL != "https://feed.example/rss?a=1&b=2" || env["ARANEAE_RUN_ID"] != "r" {
		t.Fatalf("unexpected env %v", env)
	}
}
