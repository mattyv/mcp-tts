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

func TestWithAccentTag(t *testing.T) {
	t.Setenv("ELEVENLABS_ACCENT", "Australian")
	if got := withAccentTag("hi", "eleven_v3"); got != "[Australian accent] hi" {
		t.Fatalf("got %q", got)
	}
	if got := withAccentTag("hi", "eleven_multilingual_v2"); got != "hi" {
		t.Fatalf("tag sent to a model that reads it aloud: %q", got)
	}
	t.Setenv("ELEVENLABS_ACCENT", "")
	if got := withAccentTag("hi", "eleven_v3"); got != "hi" {
		t.Fatalf("got %q", got)
	}
}

func TestRedirectToElevenLabs(t *testing.T) {
	t.Setenv("MCP_TTS_SAY_TO_ELEVENLABS", "1")
	t.Setenv("ELEVENLABS_API_KEY", "x")
	var names []string
	fail := false
	h := func(_ context.Context, _ string, req mcp.Request) (mcp.Result, error) {
		c := req.(*mcp.CallToolRequest)
		names = append(names, c.Params.Name)
		if fail && c.Params.Name == "elevenlabs_tts" {
			return errorResult("boom"), nil
		}
		return textResult("Speaking: hi"), nil
	}
	call := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "say_tts", Arguments: []byte(`{"text":"hi","rate":200}`)}}
	_, _ = redirectToElevenLabs(context.Background(), h, "tools/call", call)
	if strings.Join(names, ",") != "elevenlabs_tts" {
		t.Fatalf("calls: %v", names)
	}
	names, fail = nil, true
	_, _ = redirectToElevenLabs(context.Background(), h, "tools/call", call)
	if strings.Join(names, ",") != "elevenlabs_tts,say_tts" {
		t.Fatalf("no fallback: %v", names)
	}
}
