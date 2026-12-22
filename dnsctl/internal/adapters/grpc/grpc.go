package grpc

import (
	"context"
	"log/slog"
	"time"

	dnspb "dnsmanager/contracts"
	"dnsmanager/dnsctl/internal/dto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Adapter struct {
	conn   *grpc.ClientConn
	client dnspb.DNSServiceClient
}

func New(addr string) (*Adapter, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Adapter{
		conn:   conn,
		client: dnspb.NewDNSServiceClient(conn),
	}, nil
}

func (a *Adapter) Close() error {
	return a.conn.Close()
}

func (a *Adapter) List(ctx context.Context) (dto.ListResponse, error) {
	started := time.Now()
	response, err := a.client.List(ctx, &dnspb.ListRequest{})
	slog.DebugContext(ctx, "gRPC call finished",
		"target", a.conn.Target(), "rpc", "List", "code", status.Code(err).String(), "duration", time.Since(started))
	if err != nil {
		return dto.ListResponse{}, err
	}
	return dto.ListResponse{Addresses: response.GetAddresses()}, nil
}

func (a *Adapter) Add(ctx context.Context, request dto.AddRequest) error {
	started := time.Now()
	_, err := a.client.Add(ctx, &dnspb.ModifyDNSServerRequest{Address: request.Ip})
	slog.DebugContext(ctx, "gRPC call finished",
		"target", a.conn.Target(), "rpc", "Add", "code", status.Code(err).String(), "duration", time.Since(started))
	if err != nil {
		return err
	}
	return nil
}

func (a *Adapter) Delete(ctx context.Context, request dto.DeleteRequest) error {
	started := time.Now()
	_, err := a.client.Delete(ctx, &dnspb.ModifyDNSServerRequest{Address: request.Ip})
	slog.DebugContext(ctx, "gRPC call finished",
		"target", a.conn.Target(), "rpc", "Delete", "code", status.Code(err).String(), "duration", time.Since(started))
	if err != nil {
		return err
	}
	return nil
}
