package library

import "testing"

func BenchmarkContainsFoldPre(b *testing.B) {
	s := "Kind of Blue - Miles Davis (Remastered 1959)"
	cases := []struct {
		name string
		q    string
	}{
		{"Hit", "blue"},
		{"Miss", "zzz"},
		{"FirstByte", "kind"},
	}
	for _, tc := range cases {
		b.Run(tc.name+"/ASCII", func(b *testing.B) {
			q := tc.q
			ascii := IsASCII(q)
			for i := 0; i < b.N; i++ {
				ContainsFoldPre(s, q, ascii)
			}
		})
	}
	b.Run("Miss/NonASCII", func(b *testing.B) {
		uni := "Über Song – Ärtist"
		for i := 0; i < b.N; i++ {
			ContainsFoldPre(uni, "zzz", true)
		}
	})
}
