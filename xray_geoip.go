package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"net/netip"
	"os"
	"path/filepath"

	"github.com/golang/protobuf/proto"
)

type geoIPEntry struct {
	CIDRs []*geoIPCIDR `protobuf:"bytes,2,rep,name=cidr,proto3"`
}

func (m *geoIPEntry) Reset()         { *m = geoIPEntry{} }
func (m *geoIPEntry) String() string { return proto.CompactTextString(m) }
func (*geoIPEntry) ProtoMessage()    {}

type geoIPCIDR struct {
	IP     []byte `protobuf:"bytes,1,opt,name=ip,proto3"`
	Prefix uint32 `protobuf:"varint,2,opt,name=prefix,proto3"`
}

func (m *geoIPCIDR) Reset()         { *m = geoIPCIDR{} }
func (m *geoIPCIDR) String() string { return proto.CompactTextString(m) }
func (*geoIPCIDR) ProtoMessage()    {}

func xrayPrivateRanges() []string {
	fallback := []string{"geoip:private"}
	if getXrayBinPath() != getXrayPath() {
		return fallback
	}
	for _, key := range []string{"xray.location.asset", "XRAY_LOCATION_ASSET"} {
		if _, ok := os.LookupEnv(key); ok {
			return fallback
		}
	}
	bin, err := filepath.EvalSymlinks(getXrayPath())
	if err != nil || bin != getXrayPath() {
		return fallback
	}
	file, err := os.Open(filepath.Join(filepath.Dir(bin), "geoip.dat"))
	if err != nil {
		return fallback
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return fallback
	}
	if ranges := readPrivateRanges(file, info.Size()); len(ranges) > 0 {
		return ranges
	}
	return fallback
}

// Xray 1.8.24 reads the entire asset when resolving a GeoIP rule. GeoIPList
// stores length-delimited entries, so read each header and skip other regions.
func readPrivateRanges(file io.ReaderAt, size int64) []string {
	const countryCode = "\x0a\x07PRIVATE" // country_code, field 1
	var header [1 + binary.MaxVarintLen64 + len(countryCode)]byte
	for offset := int64(0); offset < size; {
		n, _ := file.ReadAt(header[:], offset)
		if n < 2 || header[0] != 0x0a { // GeoIPList.entry, field 1
			return nil
		}
		length, lengthBytes := binary.Uvarint(header[1:n])
		start := 1 + lengthBytes
		remaining := size - offset - int64(start)
		if lengthBytes <= 0 || length == 0 || remaining < 0 || length > uint64(remaining) {
			return nil
		}
		offset += int64(start)
		if length >= uint64(len(countryCode)) && bytes.HasPrefix(header[start:n], []byte(countryCode)) {
			if length > 64*1024 {
				return nil
			}
			data := make([]byte, int(length))
			if _, err := file.ReadAt(data, offset); err != nil {
				return nil
			}
			var entry geoIPEntry
			if err := proto.Unmarshal(data, &entry); err != nil {
				return nil
			}
			ranges := make([]string, 0, len(entry.CIDRs))
			for _, cidr := range entry.CIDRs {
				addr, ok := netip.AddrFromSlice(cidr.IP)
				if !ok || addr.Is4In6() || cidr.Prefix > uint32(addr.BitLen()) {
					return nil
				}
				ranges = append(ranges, netip.PrefixFrom(addr, int(cidr.Prefix)).String())
			}
			return ranges
		}
		offset += int64(length)
	}
	return nil
}
