package config

import (
	"os"
	"strconv"
)

type Config struct {
	Address string
	Debug   bool
	MaxBody int64
}

func Load() Config {
	address := os.Getenv("OBS_ADDRESS")
	if address == "" {
		address = "127.0.0.1:18080"
	}
	debug, _ := strconv.ParseBool(os.Getenv("OBS_DEBUG"))
	return Config{Address: address, Debug: debug, MaxBody: 1 << 20}
}
func (c Config) PublicBase() string { return "http://" + c.Address }
func (c Config) Valid() bool        { return c.Address != "" && c.MaxBody > 0 }
