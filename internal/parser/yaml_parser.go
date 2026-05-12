package parser

import "gopkg.in/yaml.v3"

type YAMLParser struct{}

func (p YAMLParser) Parse(data []byte) (map[string]interface{}, error) {
	var m map[string]interface{}

	err := yaml.Unmarshal(data, &m)
	if err != nil {
		return nil, err
	}

	return m, nil
}
