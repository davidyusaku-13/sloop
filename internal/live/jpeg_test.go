package live

import (
	"bytes"
	"testing"
	"testing/iotest"
)

func jpeg(body string) []byte {
	return append(append([]byte{0xFF, 0xD8}, body...), 0xFF, 0xD9)
}

func TestReadFramesSplitsStream(t *testing.T) {
	stream := bytes.Join([][]byte{[]byte("junk"), jpeg("one"), jpeg("two"), jpeg("three")}, nil)
	var got []string
	// OneByteReader forces markers to be split across reads.
	err := ReadFrames(iotest.OneByteReader(bytes.NewReader(stream)), func(f []byte) {
		got = append(got, string(f[2:len(f)-2]))
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"one", "two", "three"}; len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestReadFramesDropsIncompleteTail(t *testing.T) {
	stream := append(jpeg("full"), 0xFF, 0xD8, 'x')
	count := 0
	if err := ReadFrames(bytes.NewReader(stream), func([]byte) { count++ }); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("got %d frames, want 1", count)
	}
}

func TestBroadcasterSkipsSlowSubscriber(t *testing.T) {
	b := NewBroadcaster()
	ch, cancel := b.Subscribe()
	defer cancel()
	b.Publish([]byte("a"))
	b.Publish([]byte("b")) // must not block although "a" is unread
	if got := string(<-ch); got != "a" {
		t.Fatalf("got %q, want a", got)
	}
	if latest, _ := b.Latest(); string(latest) != "b" {
		t.Fatalf("latest = %q, want b", latest)
	}
}
