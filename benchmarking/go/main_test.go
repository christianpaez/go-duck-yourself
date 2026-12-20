package main

import "testing"

func BenchmarkProcess(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := process()
		if err != nil {
			b.Fatal(err)
		}

	}
}
