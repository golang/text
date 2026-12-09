package currency

import "testing"

func BenchmarkQueryRegion(b *testing.B) {
	for _, name := range []string{"tender", "historical"} {
		opts := []QueryOption{}
		if name == "historical" {
			opts = append(opts, Historical, NonTender)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				n := 0
				for it := Query(opts...); it.Next(); {
					_ = it.Region()
					n++
				}
				if n == 0 {
					b.Fatal("empty")
				}
			}
		})
	}
}
