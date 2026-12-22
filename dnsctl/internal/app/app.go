package app

import (
	"errors"
	"fmt"
	"strings"

	grpcadapter "dnsmanager/dnsctl/internal/adapters/grpc"
	"dnsmanager/dnsctl/internal/config"
	"dnsmanager/dnsctl/internal/controllers/cli"
	"dnsmanager/dnsctl/internal/usecase"
)

func Run() error {
	cfg, err := config.GetConfig()
	if err != nil {
		return fmt.Errorf("load dnsctl config: %w", err)
	}
	addr := strings.TrimSpace(cfg.DNSDAddr)
	if addr == "" {
		return errors.New("dnsd_addr must not be empty")
	}

	adapter, err := grpcadapter.New(addr)
	if err != nil {
		return fmt.Errorf("create gRPC client for %s: %w", addr, err)
	}
	defer adapter.Close()

	handler := cli.NewHandler(usecase.New(adapter))
	return handler.Register("dnsctl")
}
