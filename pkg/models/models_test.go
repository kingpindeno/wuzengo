package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

// TestDevice_JSON_MsgPack_RoundTrip tests that Device struct can be
// marshaled and unmarshaled correctly using both JSON and MsgPack.
func TestDevice_JSON_MsgPack_RoundTrip(t *testing.T) {
	device := Device{
		UUID:         "test-uuid-123",
		ThreadID:     42,
		DeviceName:   "TestDevice",
		Brand:        "TestBrand",
		Model:        "TestModel",
		Manufacturer: "TestManufacturer",
		SDKInt:       33,
		OSVersion:    "14.0",
		Battery:      85.5,
		Country:      "US",
		IP:           "192.168.1.100",
		AndroidID:    "android-id-123",
		Language:     "en_US",
		Timezone:     "America/New_York",
		Issued:       1700000000,
		LastSeen:     1700000100,
		Status:       "online",
		Command:      "test-command",
	}

	// JSON round-trip
	jsonData, err := json.Marshal(device)
	require.NoError(t, err)

	var deviceFromJSON Device
	err = json.Unmarshal(jsonData, &deviceFromJSON)
	require.NoError(t, err)
	require.Equal(t, device, deviceFromJSON)

	// MsgPack round-trip
	msgpackData, err := msgpack.Marshal(device)
	require.NoError(t, err)

	var deviceFromMsgPack Device
	err = msgpack.Unmarshal(msgpackData, &deviceFromMsgPack)
	require.NoError(t, err)
	require.Equal(t, device, deviceFromMsgPack)
}

// TestCommand_JSON_MsgPack_RoundTrip tests Command round-trip.
func TestCommand_JSON_MsgPack_RoundTrip(t *testing.T) {
	cmd := Command{
		ID:        "cmd-123",
		DeviceID:  "device-456",
		Type:      CmdCallLog,
		Payload:   []byte("test-payload"),
		CreatedAt: 1700000000,
		ExpiresAt: 1700003600,
		Delivered: false,
	}

	jsonData, err := json.Marshal(cmd)
	require.NoError(t, err)

	var cmdFromJSON Command
	err = json.Unmarshal(jsonData, &cmdFromJSON)
	require.NoError(t, err)
	require.Equal(t, cmd, cmdFromJSON)

	msgpackData, err := msgpack.Marshal(cmd)
	require.NoError(t, err)

	var cmdFromMsgPack Command
	err = msgpack.Unmarshal(msgpackData, &cmdFromMsgPack)
	require.NoError(t, err)
	require.Equal(t, cmd, cmdFromMsgPack)
}

// TestExfilData_JSON_MsgPack_RoundTrip tests ExfilData round-trip.
func TestExfilData_JSON_MsgPack_RoundTrip(t *testing.T) {
	exfil := ExfilData{
		DeviceID:  "device-123",
		Type:      ExfilText,
		Data:      "exfiltrated data",
		Lat:       37.7749,
		Lon:       -122.4194,
		Alt:       10.5,
		Timestamp: 1700000000,
	}

	jsonData, err := json.Marshal(exfil)
	require.NoError(t, err)

	var exfilFromJSON ExfilData
	err = json.Unmarshal(jsonData, &exfilFromJSON)
	require.NoError(t, err)
	require.Equal(t, exfil, exfilFromJSON)

	msgpackData, err := msgpack.Marshal(exfil)
	require.NoError(t, err)

	var exfilFromMsgPack ExfilData
	err = msgpack.Unmarshal(msgpackData, &exfilFromMsgPack)
	require.NoError(t, err)
	require.Equal(t, exfil, exfilFromMsgPack)
}

// TestVNCFrame_JSON_MsgPack_RoundTrip tests VNCFrame round-trip.
func TestVNCFrame_JSON_MsgPack_RoundTrip(t *testing.T) {
	frame := VNCFrame{
		DeviceID:  "device-123",
		Image:     []byte("base64-encoded-png-data"),
		Width:     1920,
		Height:    1080,
		Timestamp: 1700000000,
	}

	jsonData, err := json.Marshal(frame)
	require.NoError(t, err)

	var frameFromJSON VNCFrame
	err = json.Unmarshal(jsonData, &frameFromJSON)
	require.NoError(t, err)
	require.Equal(t, frame, frameFromJSON)

	msgpackData, err := msgpack.Marshal(frame)
	require.NoError(t, err)

	var frameFromMsgPack VNCFrame
	err = msgpack.Unmarshal(msgpackData, &frameFromMsgPack)
	require.NoError(t, err)
	require.Equal(t, frame, frameFromMsgPack)
}

// TestPhishExfil_JSON_MsgPack_RoundTrip tests PhishExfil round-trip.
func TestPhishExfil_JSON_MsgPack_RoundTrip(t *testing.T) {
	phish := PhishExfil{
		Target:    "example.com",
		Fields:    map[string]string{"username": "user", "password": "pass"},
		UserAgent: "Mozilla/5.0",
		IP:        "10.0.0.1",
		Timestamp: 1700000000,
	}

	jsonData, err := json.Marshal(phish)
	require.NoError(t, err)

	var phishFromJSON PhishExfil
	err = json.Unmarshal(jsonData, &phishFromJSON)
	require.NoError(t, err)
	require.Equal(t, phish, phishFromJSON)

	msgpackData, err := msgpack.Marshal(phish)
	require.NoError(t, err)

	var phishFromMsgPack PhishExfil
	err = msgpack.Unmarshal(msgpackData, &phishFromMsgPack)
	require.NoError(t, err)
	require.Equal(t, phish, phishFromMsgPack)
}
