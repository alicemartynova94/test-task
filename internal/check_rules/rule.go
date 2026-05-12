package check_rules

type IssuePriority string

const (
	LOW    IssuePriority = "LOW"
	MEDIUM IssuePriority = "MEDIUM"
	HIGH   IssuePriority = "HIGH"
)

type CheckMessage struct {
	Level    IssuePriority
	ErrorMsg string
	Tip      string
}

type Rule interface {
	Check(path, key string, value interface{}) *CheckMessage
}
