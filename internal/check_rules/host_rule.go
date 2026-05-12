package check_rules

const (
	HostKey      = "host"
	HostValue    = "0.0.0.0"
	HostErrorMsg = "binding to 0.0.0.0"
	HostTip      = "consider binding to a specific IP address"
)

type HostRule struct{}

func (a HostRule) Check(path, key string, value interface{}) *CheckMessage {
	if key == HostKey {
		if v, ok := value.(string); ok && v == HostValue {
			return &CheckMessage{
				Level:    MEDIUM,
				ErrorMsg: HostErrorMsg,
				Tip:      HostTip,
			}
		}
	}

	return nil
}
