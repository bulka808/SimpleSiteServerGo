package main

import (
	"log"
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
}

func GetConfig() Config {
	data, err := os.ReadFile("./config.yml")
	if err != nil {
		log.Fatal(err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Loaded config: %#v", config)
	return config
}
