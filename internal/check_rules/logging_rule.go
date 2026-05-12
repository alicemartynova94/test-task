package check_rules

import "strings"

const (
	LogLevelKey   = "level"
	LogPath       = "log"
	LogLevelValue = "debug"
	LogErrorMsg   = "debug logging enabled"
	LogTip        = "consider changing log level to info or higher"
)

type LoggingRule struct{}

func (l LoggingRule) Check(path, key string, value interface{}) *CheckMessage {
	if key == LogLevelKey && strings.Contains(path, LogPath) {
		if v, ok := value.(string); ok && strings.ToLower(v) == LogLevelValue {
			return &CheckMessage{
				Level:    LOW,
				ErrorMsg: LogErrorMsg,
				Tip:      LogTip,
			}
		}
	}

	return nil
}
