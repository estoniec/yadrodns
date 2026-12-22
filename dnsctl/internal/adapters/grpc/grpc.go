package grpc

import (
	"context"

	dnspb "dnsmanager/contracts"
	"dnsmanager/dnsctl/internal/dto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	return &Adapter{conn: conn, client: dnspb.NewDNSServiceClient(conn)}, nil
}

func (a *Adapter) Close() error {
	return a.conn.Close()
}

func (a *Adapter) List(ctx context.Context) (dto.ListResponse, error) {
	response, err := a.client.List(ctx, &dnspb.ListRequest{})
	if err != nil {
		return dto.ListResponse{}, err
	}
	return dto.ListResponse{Addresses: response.GetAddresses()}, nil
}
