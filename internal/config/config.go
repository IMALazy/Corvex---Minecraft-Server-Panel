package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Discord  DiscordConfig  `yaml:"discord"`
	Paths    PathsConfig    `yaml:"paths"`
}

func (c *Config) SessionKeyPath() string {
	return filepath.Join(c.Paths.DataDir, "session.key")
}

type ServerConfig struct {
	Host string `yaml:"host" default:"0.0.0.0"`
	Port int    `yaml:"port" default:"8080"`
}

type DatabaseConfig struct {
	Path string `yaml:"path" default:"./data/corvex.db"`
}

type DiscordConfig struct {
	BotTokenEncrypted   string `yaml:"bot_token_encrypted"`
	GuildID             string `yaml:"guild_id"`
	ChatChannelID       string `yaml:"chat_channel_id"`
	StatusChannelID     string `yaml:"status_channel_id"`
	LogChannelID        string `yaml:"log_channel_id"`
	WebhookURLEncrypted string `yaml:"webhook_url_encrypted"`
	AdminRoleID         string `yaml:"admin_role_id"`
}

type PathsConfig struct {
	DataDir    string `yaml:"data_dir" default:"./data"`
	ServersDir string `yaml:"servers_dir" default:"./servers"`
	BackupsDir string `yaml:"backups_dir" default:"./backups"`
	LogsDir    string `yaml:"logs_dir" default:"./logs"`
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Database: DatabaseConfig{
			Path: "./data/corvex.db",
		},
		Paths: PathsConfig{
			DataDir:    "./data",
			ServersDir: "./servers",
			BackupsDir: "./backups",
			LogsDir:    "./logs",
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	if path == "" {
		// Search default locations
		paths := []string{
			"./corvex.yaml",
			"./config/corvex.yaml",
			"/etc/corvex/corvex.yaml",
		}
		if home, _ := os.UserHomeDir(); home != "" {
			paths = append(paths, filepath.Join(home, ".config", "corvex", "corvex.yaml"))
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	// Ensure directories exist
	for _, dir := range []string{cfg.Paths.DataDir, cfg.Paths.ServersDir, cfg.Paths.BackupsDir, cfg.Paths.LogsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}
