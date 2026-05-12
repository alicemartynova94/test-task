package check_rules

import "strings"

const (
	AlgKey    = "digest-algorithm"
	AlgPath   = "storage"
	AlgErrMsg = "weak algorithm detected: "
	AlgTip    = "choose a stronger algorithm"
)

type AlgorithmRule struct{}

var weakAlgorithms = map[string]struct{}{
	"MD5":  struct{}{},
	"SHA1": struct{}{},
}

func (a AlgorithmRule) Check(path, key string, value interface{}) *CheckMessage {
	if key == AlgKey && strings.Contains(path, AlgPath) {
		v, okV := value.(string)
		_, okW := weakAlgorithms[strings.ToUpper(v)]
		if okV && okW {
			return &CheckMessage{
				Level:    HIGH,
				ErrorMsg: AlgErrMsg + v,
				Tip:      AlgTip,
			}
		}
	}

	return nil
}
