package config

import (
    "os"

    "gopkg.in/yaml.v3"
)

type TaskStatus struct {
    Done bool `yaml:"done"`
}

type Config struct {
    Editor string                `yaml:"editor"`
    Tasks  map[string]TaskStatus `yaml:"tasks"`
}

func LoadConfig(path string) (*Config, error) {
    cfg := &Config{
        Editor: "nano",
        Tasks:  make(map[string]TaskStatus),
    }
    data, err := os.ReadFile(path)
    if os.IsNotExist(err) {
        return cfg, nil
    }
    if err != nil {
        return nil, err
    }
    if err := yaml.Unmarshal(data, cfg); err != nil {
        return nil, err
    }
    return cfg, nil
}

func SaveConfig(path string, cfg *Config) error {
    data, err := yaml.Marshal(cfg)
    if err != nil {
        return err
    }
    return os.WriteFile(path, data, 0644)
}
