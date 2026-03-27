package rules

import (
	"embed"
	"regexp"
	"gopkg.in/yaml.v3"
)

//go:embed rules.yaml
var DefaultRulesContent []byte

type Rule struct {
	Name     string `yaml:"name"`
	Pattern  string `yaml:"pattern"`
	Severity string `yaml:"severity"`
	Regexp   *regexp.Regexp
}

type Config struct {
	Rules []Rule `yaml:"rules"`
}

func LoadRules() ([]Rule, error) {
	var cfg Config
	err := yaml.Unmarshal(DefaultRulesContent, &cfg)
	if err != nil {
		return nil, err
	}

	for i := range cfg.Rules {
		re, err := regexp.Compile(cfg.Rules[i].Pattern)
		if err != nil {
			return nil, err
		}
		cfg.Rules[i].Regexp = re
	}

	return cfg.Rules, nil
}
