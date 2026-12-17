package config

import (
	"encoding/json"
	"os"
)

type Difficulty int

const (
	peaceful Difficulty = iota
	easy
	medium
	hard
)

type config struct {
	RAMMinMB           int        `json:"ram_min_mb"`
	RAMMaxMB           int        `json:"ram_max_mb"`
	AllowOffline       bool       `json:"allow_offline"`
	MaxPlayers         int        `json:"max_players"`
	ViewDistance       int        `json:"view_distance"`
	SimulationDistance int        `json:"simulation_distance"`
	Difficulty         Difficulty `json:"difficulty"`
	Hardcore           bool       `json:"hardcore"`
	PvP                bool       `json:"pvp"`
}

func defaultConfig() *config {
	return &config{
		RAMMinMB:           1024,
		RAMMaxMB:           2048,
		AllowOffline:       true,
		MaxPlayers:         10,
		ViewDistance:       10,
		SimulationDistance: 10,
		Difficulty:         medium,
		Hardcore:           false,
		PvP:                true,
	}
}

func saveConfig(cfg *config, path string) error {

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(path, data, 0644)
	print("Saving config to ", path, "\n")

	if err != nil {
		return err
	}
	return nil
}

func loadConfig(path string) (*config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultConfig(), nil
	}
	if err != nil {
		return nil, err
	}
	cfg := defaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
