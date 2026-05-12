package check_rules

const (
	TLSKey      = "tls"
	TLSErrorMsg = "TLS is disabled"
	TLSTip      = "consider enabling TLS for secure communication"
)

type TLSRule struct{}

func (t TLSRule) Check(path, key string, value interface{}) *CheckMessage {
	if key == TLSKey {
		if v, ok := value.(bool); ok && v == false {
			return &CheckMessage{
				Level:    MEDIUM,
				ErrorMsg: TLSErrorMsg,
				Tip:      TLSTip,
			}
		}
	}
	return nil
}
