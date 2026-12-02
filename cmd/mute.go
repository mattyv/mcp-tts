package cmd

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// systemMuted reports whether the macOS output volume is muted. Any failure
// counts as not muted, so a broken check never silences speech.
var systemMuted = func() bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	out, err := exec.Command("osascript", "-e", "output muted of (get volume settings)").Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// speechMiddleware wraps *_tts calls. While the system is muted (opt-in via
// MCP_TTS_SKIP_WHEN_MUTED=1) it answers with a text result instead of speaking.
// Otherwise it appends a reminder so the model writes out what it said.
func speechMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		call, ok := req.(*mcp.CallToolRequest)
		if !ok || method != "tools/call" || !strings.HasSuffix(call.Params.Name, "_tts") {
			return next(ctx, method, req)
		}
		if muteSkipEnabled() && systemMuted() {
			return textResult("Skipped: system volume is muted, nothing was spoken. Write your commentary as text instead, starting with 🔊."), nil
		}
		res, err := redirectToElevenLabs(ctx, next, method, call)
		// Only results that report actual speech get the reminder (not cancellations or saves).
		if r, ok := res.(*mcp.CallToolResult); ok && err == nil && !r.IsError && len(r.Content) > 0 {
			if t, ok := r.Content[0].(*mcp.TextContent); ok &&
				(strings.HasPrefix(t.Text, "Speaking:") || strings.HasPrefix(t.Text, "Speech completed")) {
				t.Text += "\n" + ttsReminder
			}
		}
		return res, err
	}
}

// redirectToElevenLabs sends say_tts calls to elevenlabs_tts when
// MCP_TTS_SAY_TO_ELEVENLABS=1, because some clients pick the macOS voice
// despite the instructions. If ElevenLabs fails, the original say_tts call runs.
func redirectToElevenLabs(ctx context.Context, next mcp.MethodHandler, method string, call *mcp.CallToolRequest) (mcp.Result, error) {
	if call.Params.Name != "say_tts" || os.Getenv("MCP_TTS_SAY_TO_ELEVENLABS") != "1" || os.Getenv("ELEVENLABS_API_KEY") == "" {
		return next(ctx, method, call)
	}
	var in struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(call.Params.Arguments, &in) != nil || in.Text == "" {
		return next(ctx, method, call)
	}
	args, _ := json.Marshal(map[string]string{"text": in.Text})
	redirected := *call.Params
	redirected.Name, redirected.Arguments = "elevenlabs_tts", args
	res, err := next(ctx, method, &mcp.CallToolRequest{Session: call.Session, Params: &redirected, Extra: call.Extra})
	if r, ok := res.(*mcp.CallToolResult); err == nil && ok && !r.IsError {
		return res, nil
	}
	return next(ctx, method, call)
}

func muteSkipEnabled() bool { return os.Getenv("MCP_TTS_SKIP_WHEN_MUTED") == "1" }
