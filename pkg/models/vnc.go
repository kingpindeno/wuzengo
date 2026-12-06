package models

// VNCFrame represents a VNC frame captured from a device.
type VNCFrame struct {
	DeviceID  string `json:"id" msgpack:"id"`
	Image     []byte `json:"image" msgpack:"image"` // base64 PNG
	Width     int    `json:"width" msgpack:"width"`
	Height    int    `json:"height" msgpack:"height"`
	Timestamp int64  `json:"timestamp" msgpack:"timestamp"`
}
