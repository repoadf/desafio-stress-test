package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/repoadf/desafio-stress-test/internal/config"
	"github.com/repoadf/desafio-stress-test/internal/report"
	"github.com/repoadf/desafio-stress-test/internal/runner"
	"github.com/spf13/cobra"
)

var (
	flagURL         string
	flagRequests    int
	flagConcurrency int
)

var rootCmd = &cobra.Command{
	Use:   "stress-test",
	Short: "CLI para executar stress test HTTP",
	Args:  cobra.NoArgs,
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
	RunE: func(cmd *cobra.Command, _ []string) error {
		cfg, err := buildConfig(flagURL, flagRequests, flagConcurrency)
		if err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Iniciando stress test...\n")
		fmt.Fprintf(cmd.OutOrStdout(), "- URL: %s\n", cfg.URL.String())
		fmt.Fprintf(cmd.OutOrStdout(), "- Requests: %d\n", cfg.Requests)
		fmt.Fprintf(cmd.OutOrStdout(), "- Concurrency: %d\n\n", cfg.Concurrency)

		result := runner.Run(context.Background(), cfg)
		report.Print(cmd.OutOrStdout(), result)

		return nil
	},
}

func init() {
	rootCmd.Flags().StringVar(&flagURL, "url", "", "URL alvo para o stress test (obrigatório)")
	rootCmd.Flags().IntVar(&flagRequests, "requests", 0, "Total de requisições (obrigatório e > 0)")
	rootCmd.Flags().IntVar(&flagConcurrency, "concurrency", 0, "Número de requisições simultâneas (obrigatório e > 0)")
}

func buildConfig(rawURL string, requests int, concurrency int) (config.Config, error) {
	if rawURL == "" {
		return config.Config{}, errors.New("--url é obrigatório")
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return config.Config{}, fmt.Errorf("--url inválida: %q", rawURL)
	}

	if requests <= 0 {
		return config.Config{}, fmt.Errorf("--requests deve ser > 0 (recebido: %d)", requests)
	}
	if concurrency <= 0 {
		return config.Config{}, fmt.Errorf("--concurrency deve ser > 0 (recebido: %d)", concurrency)
	}
	if concurrency > requests {
		return config.Config{}, fmt.Errorf("--concurrency (%d) não pode ser maior que --requests (%d)", concurrency, requests)
	}

	return config.Config{
		URL:         parsed,
		Requests:    requests,
		Concurrency: concurrency,
	}, nil
}
