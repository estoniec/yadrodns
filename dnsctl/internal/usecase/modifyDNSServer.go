package usecase

import (
	"context"
	"dnsmanager/dnsctl/internal/dto"
)

type ModifyAdapter interface {
	Add(ctx context.Context, request dto.AddRequest) error
	Delete(ctx context.Context, request dto.DeleteRequest) error
}

func (u *Usecase) Add(ctx context.Context, request dto.AddRequest) error {
	err := u.dns.Add(ctx, request)
	if err != nil {
		return err
	}
	return nil
}

func (u *Usecase) Delete(ctx context.Context, request dto.DeleteRequest) error {
	err := u.dns.Delete(ctx, request)
	if err != nil {
		return err
	}
	return nil
}
