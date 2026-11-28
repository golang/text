package collate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

func TestHangulKeyDigest(t *testing.T) {
	c := New(language.Und)
	h := sha256.New()
	var buf Buffer
	for r := rune(0xAC00); r <= 0xD7A3; r++ {
		k := c.KeyFromString(&buf, string(r))
		h.Write(k)
		h.Write([]byte{0xff})
		buf.Reset()
	}
	mixed := strings.Repeat("가나다라마바사아자차카타파하", 20) + "abc한글"
	h.Write(c.KeyFromString(&buf, mixed))
	buf.Reset()
	h.Write(c.Key(&buf, []byte(mixed)))
	sum := hex.EncodeToString(h.Sum(nil))
	const want = "7c7973cdcdecdd9540f0b815e3b79c52c4f1be3256754aede0b062c449a0a9af"
	if sum != want {
		t.Fatalf("digest %s", sum)
	}
	for _, r := range []rune{0xAC00, 0xAC01, 0xB098, 0xD7A3} {
		s := string(r)
		k1 := append([]byte(nil), c.KeyFromString(&buf, s)...)
		buf.Reset()
		k2 := c.KeyFromString(&buf, norm.NFD.String(s))
		buf.Reset()
		if !bytes.Equal(k1, k2) {
			t.Fatalf("%U: syllable and NFD keys differ", r)
		}
	}
}
