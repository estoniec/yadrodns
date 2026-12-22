package cli

import (
	"context"
	"fmt"
	"time"

	"dnsmanager/dnsctl/internal/domain"

	"github.com/spf13/cobra"
)

type Usecase interface {
	List(ctx context.Context) ([]domain.DNSServer, error)
}

type Handler struct {
	usecase Usecase
}

func NewHandler(usecase Usecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) Register(root string) error {
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List configured DNS servers",
		RunE:  h.List,
		Args:  cobra.NoArgs,
	}

	rootCmd := &cobra.Command{
		Use:           root,
		Short:         "Manage DNS server settings",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	rootCmd.AddCommand(listCmd)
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
	return nil
}
