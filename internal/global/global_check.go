package global

import (
	rules "test-task/internal/check_rules"
)

type GlobalCheck struct {
	Rules []rules.Rule
}

func (g GlobalCheck) Run(data map[string]interface{}) []rules.CheckMessage {
	var checkMessages []rules.CheckMessage

	Traverse(data, "", func(path, key string, value interface{}) {
		for _, rule := range g.Rules {
			if msg := rule.Check(path, key, value); msg != nil {
				checkMessages = append(checkMessages, *msg)
			}
		}
	})

	return checkMessages
}
