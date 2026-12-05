package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/golang/protobuf/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	xrayStatsAddress = "127.0.0.1:10085"
	xrayStatsMethod  = "/xray.app.stats.command.StatsService/QueryStats"
)

var xrayStatsConn = sync.OnceValues(func() (*grpc.ClientConn, error) {
	return grpc.NewClient("passthrough:///"+xrayStatsAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithNoProxy())
})

// These ProtoMessage types mirror the QueryStats fields used by Xray. Keeping
// the wire types here avoids linking the Xray core into the panel process.
type xrayStatsRequest struct {
	Pattern string `protobuf:"bytes,1,opt,name=pattern,proto3"`
}

func (m *xrayStatsRequest) Reset()         { *m = xrayStatsRequest{} }
func (m *xrayStatsRequest) String() string { return proto.CompactTextString(m) }
func (*xrayStatsRequest) ProtoMessage()    {}

type xrayStatsResponse struct {
	Stat []*xrayStat `protobuf:"bytes,1,rep,name=stat,proto3"`
}

func (m *xrayStatsResponse) Reset()         { *m = xrayStatsResponse{} }
func (m *xrayStatsResponse) String() string { return proto.CompactTextString(m) }
func (*xrayStatsResponse) ProtoMessage()    {}

type xrayStat struct {
	Name  string `protobuf:"bytes,1,opt,name=name,proto3"`
	Value int64  `protobuf:"varint,2,opt,name=value,proto3"`
}

func (m *xrayStat) Reset()         { *m = xrayStat{} }
func (m *xrayStat) String() string { return proto.CompactTextString(m) }
func (*xrayStat) ProtoMessage()    {}

func queryXrayStats(ctx context.Context, pattern string) ([]*xrayStat, error) {
	conn, err := xrayStatsConn()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var response xrayStatsResponse
	if err := conn.Invoke(ctx, xrayStatsMethod, &xrayStatsRequest{Pattern: pattern}, &response); err != nil {
		return nil, fmt.Errorf("查询 Xray 流量: %w", err)
	}
	return response.Stat, nil
}
