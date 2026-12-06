package models

// ExfilType represents the type of exfiltrated data.
type ExfilType string

const (
	// ExfilText represents text-based exfiltration (SMS, call logs, contacts, etc.).
	ExfilText ExfilType = "t"
	// ExfilLocation represents location data exfiltration.
	ExfilLocation ExfilType = "l"
	// ExfilCamera represents camera capture exfiltration.
	ExfilCamera ExfilType = "c"
	// ExfilRegister represents device registration exfiltration.
	ExfilRegister ExfilType = "a"
	// ExfilRegNew represents new device registration exfiltration.
	ExfilRegNew ExfilType = "ac"
)

// ExfilData represents exfiltrated data from a device.
type ExfilData struct {
	DeviceID  string    `json:"id" msgpack:"id"`
	Type      ExfilType `json:"type" msgpack:"type"`
	Data      string    `json:"data,omitempty" msgpack:"data,omitempty"`
	Lat       float64   `json:"lat,omitempty" msgpack:"lat,omitempty"`
	Lon       float64   `json:"lon,omitempty" msgpack:"lon,omitempty"`
	Alt       float64   `json:"alt,omitempty" msgpack:"alt,omitempty"`
	Timestamp int64     `json:"timestamp" msgpack:"timestamp"`
}
