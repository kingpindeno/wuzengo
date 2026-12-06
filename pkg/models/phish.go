package models

// PhishExfil represents phishing data exfiltrated from a victim.
type PhishExfil struct {
	Target    string            `json:"target" msgpack:"target"`
	Fields    map[string]string `json:"fields" msgpack:"fields"`
	UserAgent string            `json:"user_agent" msgpack:"user_agent"`
	IP        string            `json:"ip" msgpack:"ip"`
	Timestamp int64             `json:"timestamp" msgpack:"timestamp"`
}
