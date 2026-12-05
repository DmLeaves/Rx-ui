package main

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestGetXrayStats_WithMockXrayAPI(t *testing.T) {
	listener := bufconn.Listen(64 * 1024)
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "xray.app.stats.command.StatsService",
		HandlerType: (*interface{})(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "QueryStats",
			Handler: func(_ any, _ context.Context, decode func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
				var request xrayStatsRequest
				if err := decode(&request); err != nil {
					return nil, err
				}
				if request.Pattern != "inbound>>>" {
					t.Errorf("unexpected query pattern: %q", request.Pattern)
				}
				return &xrayStatsResponse{Stat: []*xrayStat{
					{Name: "inbound>>>demo_tag>>>traffic>>>uplink", Value: 1 << 40},
					{Name: "inbound>>>demo_tag>>>traffic>>>downlink", Value: 666},
				}}, nil
			},
		}},
	}, nil)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///xray-test",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	oldConn := xrayStatsConn
	xrayStatsConn = func() (*grpc.ClientConn, error) { return conn, nil }
	oldRun := xrayRunning.Swap(true)
	t.Cleanup(func() {
		xrayStatsConn = oldConn
		xrayRunning.Store(oldRun)
	})

	stats, err := getXrayStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0] != (TrafficStats{Tag: "demo_tag", Uplink: 1 << 40, Downlink: 666}) {
		t.Fatalf("unexpected stats: %#v", stats)
	}
}
