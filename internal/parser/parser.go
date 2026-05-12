package parser

import "fmt"

type Parser interface {
	Parse(data []byte) (map[string]interface{}, error)
}

type ParsersManager struct {
	Parsers []Parser
}

func NewParsersManager() *ParsersManager {
	return &ParsersManager{
		Parsers: []Parser{},
	}
}

func (m ParsersManager) Parse(data []byte) (map[string]interface{}, error) {
	var errs []error

	for _, parser := range m.Parsers {
		parsed, err := parser.Parse(data)
		if err == nil {
			return parsed, nil
		}
		errs = append(errs, err)
	}

	return nil, fmt.Errorf("unable to parse data: %v", errs)
}
