package hit

// StringMatch is specifically one YARA string that matched inside a file.
type StringMatch struct {
	Name   string `json:"name"`
	Offset uint64 `json:"offset"`
	Data   []byte `json:"data"`
}

// Hit is the single time a rule fired on one event or file.
type Hit struct {
	RuleID    string            `json:"rule_id"`
	RuleTitle string            `json:"rule_title"`
	Engine    string            `json:"engine"`
	Source    string            `json:"source"`
	Line      int               `json:"line,omitempty"`
	Fields    map[string]string `json:"fields"`
	Strings   []StringMatch     `json:"strings,omitempty"`
}
