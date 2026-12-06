package c2

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"wuzengo/internal/config"
	"wuzengo/pkg/models"
)

func newTestRegistry(t *testing.T) Registry {
	t.Helper()
	dbPath := t.TempDir()
	cfg := &config.DatabaseConfig{Path: dbPath}
	r, err := NewRegistry(cfg)
	require.NoError(t, err)
	return r
}

func TestRegistry_DeviceCRUD(t *testing.T) {
	ctx := context.Background()
	r := newTestRegistry(t)
	defer r.Close()

	// Create device
	device := &models.Device{
		UUID:         "test-uuid-1",
		ThreadID:     12345,
		DeviceName:   "Test Device",
		Brand:        "Google",
		Model:        "Pixel 7",
		Manufacturer: "Google",
		SDKInt:       33,
		OSVersion:    "13",
		Battery:      85.5,
		Country:      "US",
		IP:           "192.168.1.100",
		AndroidID:    "android-id-123",
		Language:     "en_US",
		Timezone:     "America/New_York",
		Issued:       time.Now().Unix(),
		LastSeen:     time.Now().Unix(),
		Status:       "online",
	}

	err := r.CreateDevice(ctx, device)
	require.NoError(t, err)

	// Get device by UUID
	got, err := r.GetDevice(ctx, "test-uuid-1")
	require.NoError(t, err)
	require.Equal(t, device.UUID, got.UUID)
	require.Equal(t, device.ThreadID, got.ThreadID)
	require.Equal(t, device.Battery, got.Battery)

	// Update device (change battery)
	device.Battery = 72.0
	device.LastSeen = time.Now().Unix()
	err = r.UpdateDevice(ctx, device)
	require.NoError(t, err)

	got, err = r.GetDevice(ctx, "test-uuid-1")
	require.NoError(t, err)
	require.Equal(t, 72.0, got.Battery)

	// List devices
	devices, err := r.ListDevices(ctx)
	require.NoError(t, err)
	require.Len(t, devices, 1)
	require.Equal(t, device.UUID, devices[0].UUID)

	// Get device by ThreadID
	got, err = r.GetDeviceByThreadID(ctx, 12345)
	require.NoError(t, err)
	require.Equal(t, device.UUID, got.UUID)

	// Delete device
	err = r.DeleteDevice(ctx, "test-uuid-1")
	require.NoError(t, err)

	// Verify deleted
	_, err = r.GetDevice(ctx, "test-uuid-1")
	require.Error(t, err)

	devices, err = r.ListDevices(ctx)
	require.NoError(t, err)
	require.Empty(t, devices)
}

func TestRegistry_CommandQueue(t *testing.T) {
	ctx := context.Background()
	r := newTestRegistry(t)
	defer r.Close()

	// Create a device first
	device := &models.Device{
		UUID:       "device-for-cmd",
		ThreadID:   999,
		DeviceName: "Cmd Device",
		Brand:      "Test",
		Model:      "Test",
		SDKInt:     30,
		Status:     "online",
		Issued:     time.Now().Unix(),
		LastSeen:   time.Now().Unix(),
	}
	require.NoError(t, r.CreateDevice(ctx, device))

	// CreateCommand
	cmd := &models.Command{
		ID:        "cmd-1",
		DeviceID:  "device-for-cmd",
		Type:      models.CmdCallLog,
		Payload:   []byte("{}"),
		CreatedAt: time.Now().Unix(),
		ExpiresAt: time.Now().Add(1 * time.Hour).Unix(),
		Delivered: false,
	}
	err := r.CreateCommand(ctx, cmd)
	require.NoError(t, err)

	// GetPendingCommand
	got, err := r.GetPendingCommand(ctx, "device-for-cmd")
	require.NoError(t, err)
	require.Equal(t, cmd.ID, got.ID)
	require.Equal(t, cmd.DeviceID, got.DeviceID)
	require.False(t, got.Delivered)

	// MarkCommandDelivered
	err = r.MarkCommandDelivered(ctx, "cmd-1")
	require.NoError(t, err)

	// Should not get delivered command again
	got, err = r.GetPendingCommand(ctx, "device-for-cmd")
	require.Error(t, err) // No pending commands

	// TTL Cleanup - create expired command
	expiredCmd := &models.Command{
		ID:        "cmd-expired",
		DeviceID:  "device-for-cmd",
		Type:      models.CmdAllSMS,
		Payload:   []byte("{}"),
		CreatedAt: time.Now().Add(-2 * time.Hour).Unix(),
		ExpiresAt: time.Now().Add(-1 * time.Hour).Unix(), // Already expired
		Delivered: false,
	}
	require.NoError(t, r.CreateCommand(ctx, expiredCmd))

	// CleanupExpiredCommands should remove it
	err = r.CleanupExpiredCommands(ctx)
	require.NoError(t, err)

	// Should not find expired command
	_, err = r.GetPendingCommand(ctx, "device-for-cmd")
	require.Error(t, err)
}
