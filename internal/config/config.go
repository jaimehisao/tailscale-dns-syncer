package config

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Config holds the application configuration.
type Config struct {
	TailscaleAPIKey    string `mapstructure:"tailscale_api_key"`
	CloudflareAPIToken string `mapstructure:"cloudflare_api_token"`
	Tailnet            string `mapstructure:"tailnet"`
	ZoneID             string `mapstructure:"zone_id"`
	DomainName         string `mapstructure:"domain_name"`
	DryRun             bool   `mapstructure:"dry_run"`
	TailscaleTag       string `mapstructure:"tailscale_tag"`
	MetricsAddr        string `mapstructure:"metrics_addr"`
	RateLimitRPS       int    `mapstructure:"rate_limit_rps"`
	RateLimitBurst     int    `mapstructure:"rate_limit_burst"`
	TailscaleAPIURL    string `mapstructure:"tailscale_api_url"`
}

// Load loads the configuration from file, environment variables, and flags.
func Load() (*Config, error) {
	var cfg Config

	// Set up viper
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("/etc/tailscale-cloudflare-dns/")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Set up flags
	cmd := &cobra.Command{}
	cmd.Flags().Bool("dry-run", false, "Print changes without making them")
	viper.BindPFlag("dry_run", cmd.Flags().Lookup("dry-run"))
	cmd.Flags().String("tailscale-tag", "", "Tailscale tag to filter devices by")
	viper.BindPFlag("tailscale_tag", cmd.Flags().Lookup("tailscale-tag"))
	cmd.Flags().String("metrics-addr", ":8080", "Address to listen on for metrics")
	viper.BindPFlag("metrics_addr", cmd.Flags().Lookup("metrics-addr"))
	cmd.Flags().Int("rate-limit-rps", 4, "Rate limit in requests per second")
	viper.BindPFlag("rate_limit_rps", cmd.Flags().Lookup("rate-limit-rps"))
	cmd.Flags().Int("rate-limit-burst", 1, "Rate limit burst")
	viper.BindPFlag("rate_limit_burst", cmd.Flags().Lookup("rate-limit-burst"))
	cmd.Flags().String("tailscale-api-url", "https://api.tailscale.com", "Tailscale API URL")
	viper.BindPFlag("tailscale_api_url", cmd.Flags().Lookup("tailscale-api-url"))

	// Read config
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	// Unmarshal config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
