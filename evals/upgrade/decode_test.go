package ingest

import (
	"bytes"
	"encoding/json"
	"testing"
)

type Event struct {
	ID     int64    `json:"id"`
	Region string   `json:"region"`
	Tags   []string `json:"tags"`
	OK     bool     `json:"ok"`
}

func BenchmarkDecode(b *testing.B) {
	row := []byte(`{"id":123456789,"region":"eu-west","tags":["paid","retry"],"ok":true}`)
	for _, size := range []struct {
		name string
		n    int
	}{{"one", 1}, {"batch", 256}} {
		b.Run(size.name, func(b *testing.B) {
			src := bytes.Join([][]byte{[]byte("["), bytes.Repeat(append(bytes.Clone(row), ','), size.n-1), row, []byte("]")}, nil)
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				var events []Event
				if err := json.Unmarshal(src, &events); err != nil {
					b.Fatal(err)
				}
				if len(events) != size.n || events[size.n-1].ID != 123456789 {
					b.Fatal("bad decode")
				}
			}
		})
	}
}
