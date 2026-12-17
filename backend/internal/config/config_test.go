package config

import (
	"testing"
)

func TestFirstRun(t *testing.T) {
	example := defaultConfig()
	// this will test if load will return the default config
	data, err := loadConfig("tmp/config.json")
	if err != nil {
		t.Fatalf("Error loading config: %v", err)
	}
	if data == nil {
		t.Fatal("Expected the default config")
	}
	if *data != *example {
		t.Fatalf("Expected the default config, got: %v", data)
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	example := &config{
		RAMMinMB:           2048,
		RAMMaxMB:           9048,
		AllowOffline:       false,
		MaxPlayers:         10,
		ViewDistance:       10,
		SimulationDistance: 10,
		Difficulty:         easy,
		Hardcore:           true,
		PvP:                false,
	}
	err := saveConfig(example, "/tmp/config.json")
	if err != nil {
		t.Fatalf("Error saving config: %v", err)
	}
	data, err := loadConfig("/tmp/config.json")
	if err != nil {
		t.Fatalf("Error loading config: %v", err)
	}
	if data == nil {
		t.Fatal("Expected the saved config")
	}
	if *data != *example {
		t.Fatalf("Expected the saved config, got: %v", data)
	}
}

// holy function name
func TestSaveLoadSaveLoadConfig(t *testing.T) {
	example := &config{
		RAMMinMB:           2048,
		RAMMaxMB:           9048,
		AllowOffline:       false,
		MaxPlayers:         10,
		ViewDistance:       10,
		SimulationDistance: 10,
		Difficulty:         easy,
		Hardcore:           true,
		PvP:                false,
	}
	err := saveConfig(example, "/tmp/config.json")
	if err != nil {
		t.Fatalf("Error saving config: %v", err)
	}
	data, err := loadConfig("/tmp/config.json")
	if err != nil {
		t.Fatalf("Error loading config: %v", err)
	}
	if data == nil {
		t.Fatal("Expected the saved config")
	}
	if *data != *example {
		t.Fatalf("Expected the saved config, got: %v", data)
	}

	example = &config{
		RAMMinMB:           2048,
		RAMMaxMB:           9048,
		AllowOffline:       false,
		MaxPlayers:         10,
		ViewDistance:       10,
		SimulationDistance: 10,
		Difficulty:         hard,
		Hardcore:           true,
		PvP:                true,
	}
	err = saveConfig(example, "/tmp/config.json")
	if err != nil {
		t.Fatalf("Error saving config: %v", err)
	}
	data, err = loadConfig("/tmp/config.json")
	if err != nil {
		t.Fatalf("Error loading config: %v", err)
	}
	if data == nil {
		t.Fatal("Expected the saved config")
	}
	if *data != *example {
		t.Fatalf("Expected the saved config, got: %v", data)
	}
}
