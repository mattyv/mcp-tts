package cmd

import (
	"os"
	"strings"
)

// serverInstructions returns the instructions sent to every client on connect.
// They tell the model how to use the speech tools: which tool to prefer, speak
// briefly, keep detail in text, and always leave a visible record of what was
// spoken.
func serverInstructions() string {
	if os.Getenv("ELEVENLABS_API_KEY") != "" {
		return "Speak with elevenlabs_tts. Fall back to say_tts only if elevenlabs_tts fails, and do not use the generic tts picker.\n\n" + speechGuide
	}
	return speechGuide
}

const speechGuide = `These tools speak aloud. Use them like a colleague's running commentary, not a read-aloud of your answer.

- Speak one or two short sentences: what you think, what just happened, or what you are about to do.
- Put detail in text on screen: tables, diagrams, numbers, code, paths and anything that needs reading. Never read those aloud.
- After every spoken line, write what you said as a short visible note at the start of your reply, before any details, formatted as: 🔊 <exact words spoken>. The listener may be muted or away, so the text must stand alone.
- If a tool result says speech was skipped (for example the volume is muted), do not retry. Write the same commentary as text.`

// ttsReminder is appended to each successful speech result, because clients
// do not always surface server instructions.
const ttsReminder = "Reminder: now write what you just said as a visible note starting with 🔊, before any details."

// withAccentTag prefixes an eleven_v3 audio tag such as "[Australian accent]"
// when ELEVENLABS_ACCENT is set. Older models read tags aloud, so they are left alone.
func withAccentTag(text, modelID string) string {
	accent := strings.TrimSpace(os.Getenv("ELEVENLABS_ACCENT"))
	if accent == "" || !strings.HasPrefix(modelID, "eleven_v3") {
		return text
	}
	return "[" + accent + " accent] " + text
}
