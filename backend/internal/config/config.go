package config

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
