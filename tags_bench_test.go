package tmi

import (
	"bytes"
	"os"
	"runtime"
	"testing"
)

func benchmarkLines(b *testing.B) [][]byte {
	b.Helper()
	const line = "@badge-info=subscriber/7;badges=subscriber/6;color=#0099FF;display-name=PotatBotat;" +
		"emotes=;first-msg=0;flags=;id=ac2ee747-93cd-4410-932a-8a399b70bd96;mod=0;returning-chatter=0;" +
		"room-id=865895441;subscriber=1;tmi-sent-ts=1758960037026;turbo=0;user-id=865895441;user-type= " +
		":potatbotat!potatbotat@potatbotat.tmi.twitch.tv PRIVMSG #potatbotat :hello"
	path := os.Getenv("TMI_BENCH_CORPUS")
	if path == "" {
		return [][]byte{[]byte(line)}
	}
	data, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		b.Fatal(err)
	}
	return bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
}

// Include eager tag indexing to match the tmi-rs benchmark.
func BenchmarkParseIRCMessage1000(b *testing.B) {
	if os.Getenv("TMI_BENCH_CORPUS") == "" {
		b.Skip("set TMI_BENCH_CORPUS to the tmi-rs benches/data.txt file")
	}
	lines := benchmarkLines(b)
	if len(lines) < 1000 {
		b.Fatalf("benchmark needs 1000 lines, got %d", len(lines))
	}
	lines = lines[:1000]
	for i, line := range lines {
		lines[i] = bytes.Clone(bytes.TrimSuffix(line, []byte("\r")))
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, line := range lines {
			msg, err := ParseIRCMessage(line)
			if err != nil {
				b.Fatal(err)
			}
			tags := indexTags(msg.tags)
			runtime.KeepAlive(tags)
			runtime.KeepAlive(msg)
		}
	}
}

func BenchmarkTags(b *testing.B) {
	lines := benchmarkLines(b)
	messages := make([]IRCMessage, len(lines))
	for i, line := range lines {
		msg, err := ParseIRCMessage(line)
		if err != nil {
			b.Fatalf("line %d: %v", i+1, err)
		}
		messages[i] = msg
	}
	b.ReportAllocs()
	total, i := 0, 0
	for b.Loop() {
		for key, value := range messages[i].Tags() {
			total += len(key) + len(value)
		}
		i++
		if i == len(messages) {
			i = 0
		}
	}
	if total == 0 {
		b.Fatal("no tags")
	}
}

func BenchmarkParseMessage(b *testing.B) {
	lines := benchmarkLines(b)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if _, err := ParseMessage(lines[i]); err != nil {
			b.Fatalf("line %d: %v", i+1, err)
		}
		i++
		if i == len(lines) {
			i = 0
		}
	}
}
