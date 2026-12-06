package models

// Device represents an Android device connected to the C2 server.
type Device struct {
	UUID         string  `json:"id" msgpack:"id"`
	ThreadID     int     `json:"thread_id" msgpack:"thread_id"`
	DeviceName   string  `json:"device" msgpack:"device"`
	Brand        string  `json:"brand" msgpack:"brand"`
	Model        string  `json:"model" msgpack:"model"`
	Manufacturer string  `json:"manufacturer" msgpack:"manufacturer"`
	SDKInt       int     `json:"sdk_int" msgpack:"sdk_int"`
	OSVersion    string  `json:"os_version" msgpack:"os_version"`
	Battery      float64 `json:"battery" msgpack:"battery"`
	Country      string  `json:"country" msgpack:"country"`
	IP           string  `json:"ip" msgpack:"ip"`
	AndroidID    string  `json:"android_id" msgpack:"android_id"`
	Language     string  `json:"language" msgpack:"language"`
	Timezone     string  `json:"timezone" msgpack:"timezone"`
	Issued       int64   `json:"issued" msgpack:"issued"`
	LastSeen     int64   `json:"last_seen" msgpack:"last_seen"`
	Status       string  `json:"status" msgpack:"status"` // "online", "offline"
	Command      string  `json:"command,omitempty" msgpack:"command,omitempty"`
}
