package usecase

import (
	"context"

	"dnsmanager/dnsctl/internal/domain"
	"dnsmanager/dnsctl/internal/dto"
)

type ListAdapter interface {
	List(ctx context.Context) (dto.ListResponse, error)
}

func (u *Usecase) List(ctx context.Context) ([]domain.DNSServer, error) {
	response, err := u.dns.List(ctx)
	if err != nil {
		return nil, err
	}

	servers := make([]domain.DNSServer, len(response.Addresses))
	for i, addr := range response.Addresses {
		servers[i] = domain.DNSServer{Address: addr}
	}
	return servers, nil
}
