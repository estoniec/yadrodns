package cli

import (
	"context"
	"dnsmanager/dnsctl/internal/dto"
	"fmt"
	"log/slog"
	"net/netip"
	"time"

	"dnsmanager/dnsctl/internal/domain"

	"github.com/spf13/cobra"
)

type Usecase interface {
	List(ctx context.Context) ([]domain.DNSServer, error)
	Add(ctx context.Context, request dto.AddRequest) error
	Delete(ctx context.Context, request dto.DeleteRequest) error
}

type Handler struct {
	usecase Usecase
}

func NewHandler(usecase Usecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) Register(root string) error {
	var listCmd = []*cobra.Command{
		{
			Use:   "list",
			Short: "List configured DNS servers",
			RunE:  h.List,
			Args:  cobra.NoArgs,
		},
		{
			Use:   "add <ip>",
			Short: "Add DNS server",
			RunE: h.ModifyDNSServer(func(ctx context.Context, ip string) error {
				return h.usecase.Add(ctx, dto.AddRequest{Ip: ip})
			}),
			Args: cobra.ExactArgs(1),
		},
		{
			Use:   "delete <ip>",
			Short: "Delete DNS server",
			RunE: h.ModifyDNSServer(func(ctx context.Context, ip string) error {
				return h.usecase.Delete(ctx, dto.DeleteRequest{Ip: ip})
			}),
			Args: cobra.ExactArgs(1),
		},
	}

	rootCmd := &cobra.Command{
		Use:           root,
		Short:         "Manage DNS server settings",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	rootCmd.AddCommand(listCmd...)
	return rootCmd.Execute()
}

func (h *Handler) List(cmd *cobra.Command, _ []string) error {
	ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
	defer cancel()

	servers, err := h.usecase.List(ctx)
	if err != nil {
		return fmt.Errorf("list DNS servers: %w", err)
	}
	for _, server := range servers {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), server.Address); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "listed DNS servers", "command", "list", "count", len(servers))
	return nil
}

func (h *Handler) ModifyDNSServer(op func(ctx context.Context, ip string) error) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
		defer cancel()

		address, err := netip.ParseAddr(args[0])
		if err != nil {
			return fmt.Errorf("parse address: %w", err)
		}
		if err := op(ctx, address.String()); err != nil {
			return fmt.Errorf("%s DNS server %s: %w", cmd.Name(), address.String(), err)
		}
		slog.InfoContext(ctx, "DNS server list updated", "command", cmd.Name(), "ip", address.String())
		return nil
	}
}
