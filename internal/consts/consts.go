package consts

const (
	JSONExtension = ".json"
	HTMLExtension = ".html"
)

const (
	Before = "before"
	After  = "after"
)

type Action string

const (
	Change Action = "change"
	Add    Action = "add"
	Del    Action = "del"
	Equal  Action = "equal"
)
