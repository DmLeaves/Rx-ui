package main

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"

	"github.com/golang/protobuf/proto"
)

func TestReadPrivateRanges(t *testing.T) {
	entry, err := proto.Marshal(&geoIPEntry{CIDRs: []*geoIPCIDR{
		{IP: []byte{10, 0, 0, 0}, Prefix: 8},
		{IP: []byte{0xfc, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, Prefix: 7},
	}})
	if err != nil {
		t.Fatal(err)
	}
	other := make([]byte, 128*1024)
	copy(other, "\x0a\x02US")
	asset := binary.AppendUvarint([]byte{0x0a}, uint64(len(other)))
	asset = append(asset, other...)
	entry = append([]byte("\x0a\x07PRIVATE"), entry...)
	asset = binary.AppendUvarint(append(asset, 0x0a), uint64(len(entry)))
	asset = append(asset, entry...)

	want := []string{"10.0.0.0/8", "fc00::/7"}
	if got := readPrivateRanges(bytes.NewReader(asset), int64(len(asset))); !slices.Equal(got, want) {
		t.Fatalf("private ranges = %v, want %v", got, want)
	}
	if got := readPrivateRanges(bytes.NewReader(asset), int64(len(asset)-1)); got != nil {
		t.Fatalf("truncated asset returned %v", got)
	}
}
