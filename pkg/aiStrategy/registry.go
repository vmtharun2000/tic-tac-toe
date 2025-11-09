package aistrategy

import "fmt"

var strategies = map[string]AIPlayerStrategy{}

func RegisterStrategy(name string, strategy AIPlayerStrategy) {
	strategies[name] = strategy
}

func GetStrategy(name string) (AIPlayerStrategy, error) {
	s, ok := strategies[name]
	if !ok {
		return nil, fmt.Errorf("strategy not found: %s", name)
	}
	return s, nil
}
