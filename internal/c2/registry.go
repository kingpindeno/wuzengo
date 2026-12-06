package c2

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/dgraph-io/badger/v4/options"
	"github.com/vmihailenco/msgpack/v5"
	"wuzengo/internal/config"
	"wuzengo/pkg/models"
)

const (
	devicePrefix  = "device:"
	threadPrefix  = "thread:"
	commandPrefix = "cmd:"
	queuePrefix   = "queue:"
)

var (
	ErrDeviceNotFound  = errors.New("device not found")
	ErrCommandNotFound = errors.New("command not found")
)

// Registry interface for device and command management.
type Registry interface {
	// Devices
	CreateDevice(ctx context.Context, d *models.Device) error
	GetDevice(ctx context.Context, uuid string) (*models.Device, error)
	UpdateDevice(ctx context.Context, d *models.Device) error
	DeleteDevice(ctx context.Context, uuid string) error
	ListDevices(ctx context.Context) ([]*models.Device, error)
	GetDeviceByThreadID(ctx context.Context, threadID int) (*models.Device, error)

	// Commands
	CreateCommand(ctx context.Context, c *models.Command) error
	GetPendingCommand(ctx context.Context, deviceID string) (*models.Command, error)
	MarkCommandDelivered(ctx context.Context, commandID string) error
	CleanupExpiredCommands(ctx context.Context) error

	// Phishing
	StorePhishExfil(ctx context.Context, exfil *models.PhishExfil) error

	// Stats
	GetStats(ctx context.Context) (map[string]int, error)

	Close() error
}

// badgerRegistry implements Registry using BadgerDB.
type badgerRegistry struct {
	db      *badger.DB
	closeCh chan struct{}
	wg      sync.WaitGroup
}

// NewRegistry creates a new BadgerDB-backed registry.
func NewRegistry(cfg *config.DatabaseConfig) (Registry, error) {
	opts := badger.DefaultOptions(cfg.Path).
		WithLogger(nil).
		WithCompression(options.Snappy)

	db, err := badger.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("open badger db: %w", err)
	}

	r := &badgerRegistry{
		db:      db,
		closeCh: make(chan struct{}),
	}

	// Start TTL cleanup goroutine (every 5 minutes)
	r.wg.Add(1)
	go r.ttlCleanupLoop()

	return r, nil
}

// ttlCleanupLoop runs every 5 minutes to clean up expired commands.
func (r *badgerRegistry) ttlCleanupLoop() {
	defer r.wg.Done()
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx := context.Background()
			if err := r.CleanupExpiredCommands(ctx); err != nil {
				// Log error but continue
			}
		case <-r.closeCh:
			return
		}
	}
}

// --- Device Operations ---

func (r *badgerRegistry) CreateDevice(ctx context.Context, d *models.Device) error {
	return r.db.Update(func(txn *badger.Txn) error {
		// Check if device already exists
		deviceKey := []byte(devicePrefix + d.UUID)
		_, err := txn.Get(deviceKey)
		if err == nil {
			return fmt.Errorf("device %s already exists", d.UUID)
		}
		if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}

		// Serialize device
		data, err := msgpack.Marshal(d)
		if err != nil {
			return fmt.Errorf("marshal device: %w", err)
		}

		// Write device
		if err := txn.Set(deviceKey, data); err != nil {
			return err
		}

		// Write thread index
		threadKey := []byte(threadPrefix + fmt.Sprintf("%d", d.ThreadID))
		uuidBytes := []byte(d.UUID)
		return txn.Set(threadKey, uuidBytes)
	})
}

func (r *badgerRegistry) GetDevice(ctx context.Context, uuid string) (*models.Device, error) {
	var device *models.Device
	err := r.db.View(func(txn *badger.Txn) error {
		deviceKey := []byte(devicePrefix + uuid)
		item, err := txn.Get(deviceKey)
		if errors.Is(err, badger.ErrKeyNotFound) {
			return ErrDeviceNotFound
		}
		if err != nil {
			return err
		}

		return item.Value(func(val []byte) error {
			device = &models.Device{}
			return msgpack.Unmarshal(val, device)
		})
	})
	return device, err
}

func (r *badgerRegistry) UpdateDevice(ctx context.Context, d *models.Device) error {
	return r.db.Update(func(txn *badger.Txn) error {
		deviceKey := []byte(devicePrefix + d.UUID)
		_, err := txn.Get(deviceKey)
		if errors.Is(err, badger.ErrKeyNotFound) {
			return ErrDeviceNotFound
		}
		if err != nil {
			return err
		}

		data, err := msgpack.Marshal(d)
		if err != nil {
			return fmt.Errorf("marshal device: %w", err)
		}

		return txn.Set(deviceKey, data)
	})
}

func (r *badgerRegistry) DeleteDevice(ctx context.Context, uuid string) error {
	return r.db.Update(func(txn *badger.Txn) error {
		// Get device first to know ThreadID for index cleanup
		deviceKey := []byte(devicePrefix + uuid)
		item, err := txn.Get(deviceKey)
		if errors.Is(err, badger.ErrKeyNotFound) {
			return ErrDeviceNotFound
		}
		if err != nil {
			return err
		}

		var device models.Device
		if err := item.Value(func(val []byte) error {
			return msgpack.Unmarshal(val, &device)
		}); err != nil {
			return err
		}

		// Delete device
		if err := txn.Delete(deviceKey); err != nil {
			return err
		}

		// Delete thread index
		threadKey := []byte(threadPrefix + fmt.Sprintf("%d", device.ThreadID))
		return txn.Delete(threadKey)
	})
}

func (r *badgerRegistry) ListDevices(ctx context.Context) ([]*models.Device, error) {
	var devices []*models.Device
	err := r.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte(devicePrefix)
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			err := item.Value(func(val []byte) error {
				var d models.Device
				if err := msgpack.Unmarshal(val, &d); err != nil {
					return err
				}
				devices = append(devices, &d)
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return devices, err
}

func (r *badgerRegistry) GetDeviceByThreadID(ctx context.Context, threadID int) (*models.Device, error) {
	var uuid string
	err := r.db.View(func(txn *badger.Txn) error {
		threadKey := []byte(threadPrefix + fmt.Sprintf("%d", threadID))
		item, err := txn.Get(threadKey)
		if errors.Is(err, badger.ErrKeyNotFound) {
			return ErrDeviceNotFound
		}
		if err != nil {
			return err
		}

		return item.Value(func(val []byte) error {
			uuid = string(val)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}

	return r.GetDevice(ctx, uuid)
}

// --- Command Operations ---

func (r *badgerRegistry) CreateCommand(ctx context.Context, c *models.Command) error {
	return r.db.Update(func(txn *badger.Txn) error {
		// Write command
		commandKey := []byte(commandPrefix + c.ID)
		data, err := msgpack.Marshal(c)
		if err != nil {
			return fmt.Errorf("marshal command: %w", err)
		}
		if err := txn.Set(commandKey, data); err != nil {
			return err
		}

		// Write queue entry with score (timestamp) for ordering
		queueKey := []byte(queuePrefix + c.DeviceID + ":" + c.ID)
		scoreBytes := make([]byte, 8)
		binary.BigEndian.PutUint64(scoreBytes, uint64(c.CreatedAt))
		return txn.Set(queueKey, scoreBytes)
	})
}

func (r *badgerRegistry) GetPendingCommand(ctx context.Context, deviceID string) (*models.Command, error) {
	var cmd *models.Command
	err := r.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte(queuePrefix + deviceID + ":")
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := item.Key()
			// key format: queue:<device_id>:<command_id>
			keyStr := string(key)
			// Extract command ID from key
			prefixLen := len(queuePrefix) + len(deviceID) + 1
			if len(keyStr) <= prefixLen {
				continue
			}
			commandID := keyStr[prefixLen:]

			// Check if command exists and is not delivered
			commandKey := []byte(commandPrefix + commandID)
			cmdItem, err := txn.Get(commandKey)
			if errors.Is(err, badger.ErrKeyNotFound) {
				// Command was deleted, clean up queue entry
				continue
			}
			if err != nil {
				return err
			}

			var c models.Command
			if err := cmdItem.Value(func(val []byte) error {
				return msgpack.Unmarshal(val, &c)
			}); err != nil {
				return err
			}

			if c.Delivered {
				continue
			}

			if c.ExpiresAt > 0 && c.ExpiresAt < time.Now().Unix() {
				continue
			}

			cmd = &c
			return nil // Found first pending command
		}
		return nil
	})
	if cmd == nil {
		return nil, ErrCommandNotFound
	}
	return cmd, err
}

func (r *badgerRegistry) MarkCommandDelivered(ctx context.Context, commandID string) error {
	return r.db.Update(func(txn *badger.Txn) error {
		commandKey := []byte(commandPrefix + commandID)
		item, err := txn.Get(commandKey)
		if errors.Is(err, badger.ErrKeyNotFound) {
			return ErrCommandNotFound
		}
		if err != nil {
			return err
		}

		var c models.Command
		if err := item.Value(func(val []byte) error {
			return msgpack.Unmarshal(val, &c)
		}); err != nil {
			return err
		}

		c.Delivered = true
		data, err := msgpack.Marshal(&c)
		if err != nil {
			return fmt.Errorf("marshal command: %w", err)
		}

		return txn.Set(commandKey, data)
	})
}

func (r *badgerRegistry) CleanupExpiredCommands(ctx context.Context) error {
	now := time.Now().Unix()
	return r.db.Update(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte(commandPrefix)
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := item.Key()
			keyStr := string(key)

			var c models.Command
			if err := item.Value(func(val []byte) error {
				return msgpack.Unmarshal(val, &c)
			}); err != nil {
				continue
			}

			// Delete if expired or delivered
			if c.Delivered || (c.ExpiresAt > 0 && c.ExpiresAt < now) {
				commandID := keyStr[len(commandPrefix):]

				// Delete command
				if err := txn.Delete(key); err != nil {
					continue
				}

				// Delete queue entry
				queueKey := []byte(queuePrefix + c.DeviceID + ":" + commandID)
				_ = txn.Delete(queueKey)
			}
		}
		return nil
	})
}

// --- Stats ---

func (r *badgerRegistry) GetStats(ctx context.Context) (map[string]int, error) {
	stats := map[string]int{
		"devices":            0,
		"commands_total":     0,
		"commands_pending":   0,
		"commands_delivered": 0,
	}

	err := r.db.View(func(txn *badger.Txn) error {
		// Count devices
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte(devicePrefix)
		it := txn.NewIterator(opts)
		for it.Rewind(); it.Valid(); it.Next() {
			stats["devices"]++
		}
		it.Close()

		// Count commands
		opts.Prefix = []byte(commandPrefix)
		it = txn.NewIterator(opts)
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			var c models.Command
			if err := item.Value(func(val []byte) error {
				return msgpack.Unmarshal(val, &c)
			}); err != nil {
				continue
			}
			stats["commands_total"]++
			if c.Delivered {
				stats["commands_delivered"]++
			} else if c.ExpiresAt == 0 || c.ExpiresAt >= time.Now().Unix() {
				stats["commands_pending"]++
			}
		}
		it.Close()

		return nil
	})

	return stats, err
}

// StorePhishExfil stores a phishing exfiltration record in BadgerDB.
// Key format: phish:<timestamp>:<target>
func (r *badgerRegistry) StorePhishExfil(ctx context.Context, exfil *models.PhishExfil) error {
	key := fmt.Sprintf("phish:%d:%s", exfil.Timestamp, exfil.Target)
	data, err := json.Marshal(exfil)
	if err != nil {
		return fmt.Errorf("marshal phish exfil: %w", err)
	}
	return r.db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(key), data)
	})
}

func (r *badgerRegistry) Close() error {
	close(r.closeCh)
	r.wg.Wait()
	return r.db.Close()
}
