package cmd

// serverInstructions is sent to every client on connect. It tells the model
// how to use the speech tools: speak briefly, keep detail in text, and always
// leave a visible record of what was spoken.
const serverInstructions = `These tools speak aloud. Use them like a colleague's running commentary, not a read-aloud of your answer.

- Speak one or two short sentences: what you think, what just happened, or what you are about to do.
- Put detail in text on screen: tables, diagrams, numbers, code, paths and anything that needs reading. Never read those aloud.
- After every spoken line, write what you said as a short visible note at the start of your reply, before any details, formatted as: 🔊 <exact words spoken>. The listener may be muted or away, so the text must stand alone.
- If a tool result says speech was skipped (for example the volume is muted), do not retry. Write the same commentary as text.`

// ttsReminder is appended to each successful speech result, because clients
// do not always surface server instructions.
const ttsReminder = "Reminder: now write what you just said as a visible note starting with 🔊, before any details."
