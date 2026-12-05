// 唯一标识: qca-concurrent-20261205-A-sanitize
// workitemId: 69953
// dispatchId: 27147
//
// 本文件仅新增 util.SanitizeUserAgent 的回归测试，不修改生产实现。

package util

import (
	"strings"
	"testing"
)

func TestQCAConcurrentSanitizeEmptyInput(t *testing.T) {
	if got := SanitizeUserAgent(""); got != "" {
		t.Fatalf("SanitizeUserAgent(%q) = %q, want empty string", "", got)
	}
}

func TestQCAConcurrentSanitizePrintableASCIIBoundaries(t *testing.T) {
	// 0x1f is below the printable range and must be dropped;
	// 0x20 (space) and 0x7e ('~') are the inclusive boundaries and must be kept;
	// 0x7f (DEL) is above the printable range and must be dropped.
	input := string([]byte{0x1f, 0x20, 0x7e, 0x7f})
	const want = " ~"

	got := SanitizeUserAgent(input)
	if got != want {
		t.Fatalf("SanitizeUserAgent(%q) = %q, want %q", input, got, want)
	}
	if len(got) != 2 {
		t.Fatalf("SanitizeUserAgent(%q) length = %d, want 2", input, len(got))
	}
}

func TestQCAConcurrentSanitizeControlCharactersFiltered(t *testing.T) {
	// CR, LF, TAB, NUL and DEL must all be removed while printable neighbours remain.
	input := "a\x00b\rc\nd\te\x7ff"
	const want = "abcdef"

	if got := SanitizeUserAgent(input); got != want {
		t.Fatalf("SanitizeUserAgent(%q) = %q, want %q", input, got, want)
	}
}

func TestQCAConcurrentSanitizeOnlyControlCharacters(t *testing.T) {
	input := "\x00\x01\x02\x0a\x0d\x1f\x7f"
	const want = ""

	if got := SanitizeUserAgent(input); got != want {
		t.Fatalf("SanitizeUserAgent(%q) = %q, want %q", input, got, want)
	}
}

func TestQCAConcurrentSanitizeNonASCIIBytesFiltered(t *testing.T) {
	// Each UTF-8 byte of a multi-byte rune is outside 0x20..0x7e and must be dropped.
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"cjk", "he你好llo", "hello"},
		{"accented", "caf\xc3\xa9", "caf"},
		{"emoji", "a\U0001F600b", "ab"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeUserAgent(tc.input); got != tc.want {
				t.Fatalf("SanitizeUserAgent(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestQCAConcurrentSanitizePreservesPrintableOrder(t *testing.T) {
	const input = "Z9-a_A z~!@#$%^&*()[]{};:,.<>/?|"
	const want = "Z9-a_A z~!@#$%^&*()[]{};:,.<>/?|"

	if got := SanitizeUserAgent(input); got != want {
		t.Fatalf("SanitizeUserAgent(%q) = %q, want %q", input, got, want)
	}
}

func TestQCAConcurrentSanitizeTruncationBoundaries(t *testing.T) {
	t.Run("255 bytes kept", func(t *testing.T) {
		input := strings.Repeat("a", 255)
		const wantLen = 255
		got := SanitizeUserAgent(input)
		if got != input || len(got) != wantLen {
			t.Fatalf("SanitizeUserAgent(255 bytes) length = %d, want %d unchanged", len(got), wantLen)
		}
	})

	t.Run("256 bytes kept", func(t *testing.T) {
		input := strings.Repeat("b", 256)
		const wantLen = 256
		got := SanitizeUserAgent(input)
		if got != input || len(got) != wantLen {
			t.Fatalf("SanitizeUserAgent(256 bytes) length = %d, want %d unchanged", len(got), wantLen)
		}
	})

	t.Run("257 bytes truncated to 256", func(t *testing.T) {
		input := strings.Repeat("c", 256) + "d"
		const wantLen = 256
		want := strings.Repeat("c", 256)
		got := SanitizeUserAgent(input)
		if got != want || len(got) != wantLen {
			t.Fatalf("SanitizeUserAgent(257 bytes) = %q (len %d), want 256 'c' bytes", got, len(got))
		}
	})
}

func TestQCAConcurrentSanitizeTruncatesBeforeFiltering(t *testing.T) {
	// The implementation must cut the raw input to 256 bytes BEFORE filtering.
	// A filter-then-truncate implementation would keep the trailing printable
	// bytes that live beyond offset 256 and would fail these assertions.
	t.Run("trailing printable bytes beyond 256 dropped", func(t *testing.T) {
		input := strings.Repeat("a", 250) + strings.Repeat("\x00", 6) + "ZZZZ" // 260 bytes
		const wantLen = 250
		want := strings.Repeat("a", 250)
		got := SanitizeUserAgent(input)
		if got != want || len(got) != wantLen {
			t.Fatalf("SanitizeUserAgent(len %d) = %q (len %d), want %d 'a' bytes", len(input), got, len(got), wantLen)
		}
	})

	t.Run("control bytes inside first 256 are filtered after truncation", func(t *testing.T) {
		input := strings.Repeat("p", 254) + "\x01\x02" + "TAIL" // 260 bytes
		const wantLen = 254
		want := strings.Repeat("p", 254)
		got := SanitizeUserAgent(input)
		if got != want || len(got) != wantLen {
			t.Fatalf("SanitizeUserAgent(len %d) = %q (len %d), want %d 'p' bytes", len(input), got, len(got), wantLen)
		}
	})
}

func TestQCAConcurrentSanitizeIdempotent(t *testing.T) {
	const input = " a\x00b你c\r\n "
	const wantFirst = " abc "

	first := SanitizeUserAgent(input)
	if first != wantFirst {
		t.Fatalf("first SanitizeUserAgent(%q) = %q, want %q", input, first, wantFirst)
	}

	second := SanitizeUserAgent(first)
	if second != first {
		t.Fatalf("second SanitizeUserAgent(%q) = %q, want %q", first, second, first)
	}

	third := SanitizeUserAgent(second)
	if third != second {
		t.Fatalf("third SanitizeUserAgent(%q) = %q, want %q", second, third, second)
	}
}
