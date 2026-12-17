package uuid_test

import (
	"testing"
	stduuid "uuid"

	"github.com/DaanV2/go-uuid"
)

var (
	sinkUUID    uuid.UUID
	sinkStdUUID stduuid.UUID
	sinkString  string
)

func Benchmark_V4_New(b *testing.B) {
	b.Run("go-uuid", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkUUID = uuid.V4.New()
		}
	})

	b.Run("stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkStdUUID = stduuid.NewV4()
		}
	})
}

func Benchmark_V4_NewString(b *testing.B) {
	b.Run("go-uuid", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkString = uuid.V4.NewString()
		}
	})

	b.Run("stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkString = stduuid.NewV4().String()
		}
	})
}

func Benchmark_V4_NewParallel(b *testing.B) {
	b.Run("go-uuid", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			var u uuid.UUID
			for pb.Next() {
				u = uuid.V4.New()
			}
			sinkUUID = u
		})
	})

	b.Run("stdlib", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			var u stduuid.UUID
			for pb.Next() {
				u = stduuid.NewV4()
			}
			sinkStdUUID = u
		})
	})
}

func Benchmark_V4_NewBatch(b *testing.B) {
	const n = 1000

	b.Run("go-uuid", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = uuid.V4.NewBatch(n)
		}
	})

	b.Run("stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			batch := make([]stduuid.UUID, n)
			for i := range batch {
				batch[i] = stduuid.NewV4()
			}
		}
	})
}
