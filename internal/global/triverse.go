package global

import "fmt"

func Traverse(node interface{}, path string, check func(string, string, interface{})) {

	switch v := node.(type) {

	case map[string]interface{}:

		for k, val := range v {

			currentPath := k
			if path != "" {
				currentPath = path + "." + k
			}

			check(currentPath, k, val)

			Traverse(val, currentPath, check)
		}

	case []interface{}:

		for i, item := range v {
			Traverse(item, fmt.Sprintf("%s[%d]", path, i), check)
		}
	}
}
