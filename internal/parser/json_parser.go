package parser

import "encoding/json"

type JSONParser struct{}

func (p JSONParser) Parse(data []byte) (map[string]interface{}, error) {
	var m map[string]interface{}

	err := json.Unmarshal(data, &m)
	if err != nil {
		return nil, err
	}

	return m, nil
}
