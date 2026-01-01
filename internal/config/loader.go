package config

import (
	"afyaflow-research/pkg/types"
	"encoding/json"
	"io/ioutil"
)

// LoadModels reads the scoring models from JSON
func LoadModels(path string) []types.ScoringModel {
	var m []types.ScoringModel
	bytes, _ := ioutil.ReadFile(path)
	json.Unmarshal(bytes, &m)
	return m
}

// LoadMetrics reads the metric definitions from JSON
func LoadMetrics(path string) []types.MetricDefinition {
	var m []types.MetricDefinition
	bytes, _ := ioutil.ReadFile(path)
	json.Unmarshal(bytes, &m)
	return m
}

// LoadRules reads the scoring rules from JSON
func LoadRules(path string) []types.PointRule {
	var r []types.PointRule
	bytes, _ := ioutil.ReadFile(path)
	json.Unmarshal(bytes, &r)
	return r
}

// SimulationConfig controls reproducibility
type SimulationConfig struct {
	Seed         int64 `json:"seed"`
	UseFixedSeed bool  `json:"use_fixed_seed"`
}

// LoadSimulationConfig reads the seed settings
func LoadSimulationConfig(path string) SimulationConfig {
	var c SimulationConfig
	bytes, _ := ioutil.ReadFile(path)
	json.Unmarshal(bytes, &c)
	return c
}
