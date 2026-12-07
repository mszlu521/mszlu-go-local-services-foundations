package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

type config struct {
	Addr    string
	Name    string
	DataDir string
}

func loadConfig() (config, error) {
	value := func(key, fallback string) string {
		if text := os.Getenv(key); text != "" {
			return text
		}
		return fallback
	}
	result := config{
		Addr: value("APP_ADDR", "127.0.0.1:19080"),
		Name: value("APP_NAME", "local-notes"),
	}
	host, port, err := net.SplitHostPort(result.Addr)
	if err != nil || (host != "127.0.0.1" && host != "0.0.0.0") {
		return config{}, errors.New("APP_ADDR must use 127.0.0.1 or 0.0.0.0 and a numeric port")
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 0 || number > 65535 {
		return config{}, errors.New("APP_ADDR port must be between 0 and 65535")
	}
	result.DataDir, err = filepath.Abs(value("APP_DATA_DIR", "data"))
	if err != nil {
		return config{}, err
	}
	return result, nil
}
