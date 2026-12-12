package tmi

import (
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestParsePageBoundary(t *testing.T) {
	const tail = ":tmi.twitch.tv CLEARCHAT #potatbotat :ryanpotat"
	for _, line := range []string{tail, "@room-id=865895441;target-user-id=457260003 " + tail} {
		msg, err := ParseIRCMessage(readOnlyPageEnd(t, line))
		if err != nil || msg.Command != "CLEARCHAT" || string(msg.Text) != "ryanpotat" {
			t.Fatalf("ParseIRCMessage(%q) = %+v, %v", line, msg, err)
		}
	}

	tags := indexTags(readOnlyPageEnd(t, strings.Repeat("k=v;", 16)+"last=ok"))
	if value, ok := tags.get("last"); !ok || string(value) != "ok" {
		t.Fatalf("last tag = %q, %v", value, ok)
	}
}

func readOnlyPageEnd(t *testing.T, s string) []byte {
	t.Helper()
	size := os.Getpagesize()
	mem, err := syscall.Mmap(-1, 0, 2*size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := syscall.Munmap(mem); err != nil {
			t.Error(err)
		}
	})
	input := mem[size-len(s) : size : size]
	copy(input, s)
	if err := syscall.Mprotect(mem[:size], syscall.PROT_READ); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mprotect(mem[size:], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}
	return input
}
