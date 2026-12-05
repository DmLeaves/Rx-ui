package main

import "testing"

func TestInboundTraffic(t *testing.T) {
	stats := inboundTraffic([]*xrayStat{
		{Name: "inbound>>>demo_tag>>>traffic>>>uplink", Value: 333},
		{Name: "inbound>>>demo_tag>>>traffic>>>downlink", Value: 666},
		{Name: "inbound>>>api>>>traffic>>>uplink", Value: 99},
		{Name: "user>>>clt-123>>>traffic>>>downlink", Value: 71},
	})
	if len(stats) != 1 || stats[0] != (TrafficStats{Tag: "demo_tag", Uplink: 333, Downlink: 666}) {
		t.Fatalf("unexpected inbound traffic: %#v", stats)
	}
}
