package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSpeechMiddleware(t *testing.T) {
	orig := systemMuted
	defer func() { systemMuted = orig }()
	reached := false
	h := speechMiddleware(func(context.Context, string, mcp.Request) (mcp.Result, error) {
		reached = true
		return textResult("spoke"), nil
	})
	call := func(name string) {
		reached = false
		_, _ = h(context.Background(), "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name}})
	}
	t.Setenv("MCP_TTS_SKIP_WHEN_MUTED", "1")
	systemMuted = func() bool { return true }
	call("elevenlabs_tts")
	if reached {
		t.Fatal("spoke while muted")
	}
	systemMuted = func() bool { return false }
	call("elevenlabs_tts")
	if !reached {
		t.Fatal("skipped while unmuted")
	}
	var got *mcp.CallToolResult
	h2 := speechMiddleware(func(context.Context, string, mcp.Request) (mcp.Result, error) {
		got = textResult("Speaking: hi")
		return got, nil
	})
	_, _ = h2(context.Background(), "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "elevenlabs_tts"}})
	if !strings.Contains(got.Content[0].(*mcp.TextContent).Text, "🔊") {
		t.Fatal("reminder not appended")
	}
	systemMuted = func() bool { return true }
	call("some_other_tool")
	if !reached {
		t.Fatal("non-tts tool must pass through")
	}
}
