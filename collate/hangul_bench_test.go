package collate

import (
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func BenchmarkKeyHangul(b *testing.B) {
	c := New(language.Und)
	for _, n := range []int{32, 128} {
		s := strings.Repeat("가나다한글", n/5)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var buf Buffer
			b.ReportAllocs()
			b.SetBytes(int64(len(s)))
			for i := 0; i < b.N; i++ {
				c.KeyFromString(&buf, s)
				buf.Reset()
			}
		})
	}
}
