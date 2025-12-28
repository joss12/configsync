package config

type Config struct {
	Version int               `json:"version"`
	Data    map[string]string `json:"data"`
}
