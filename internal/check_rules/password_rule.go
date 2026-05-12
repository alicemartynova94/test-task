package check_rules

import "strings"

const (
	PasswordKey        = "password"
	PasswordErrMessage = "password is plain"
	PasswordTip        = "consider using environment variables or secrets management"
)

type PasswordRule struct{}

func (p PasswordRule) Check(path, key string, value interface{}) *CheckMessage {
	if key == PasswordKey {
		if isPlainPassword(value) {
			return &CheckMessage{
				Level:    HIGH,
				ErrorMsg: PasswordErrMessage,
				Tip:      PasswordTip,
			}
		}
	}

	return nil
}

func isPlainPassword(password interface{}) bool {
	switch v := password.(type) {
	case string:
		if strings.HasPrefix(v, "${") {
			return false
		}
	}

	return true
}
