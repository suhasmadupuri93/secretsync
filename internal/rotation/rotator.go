package rotation

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/suhasmadupuri93/secretsync/internal/vault"
)

type Strategy string

const (
	StrategyRandomHex Strategy = "random_hex"
	StrategyUUID      Strategy = "uuid"
)

type Rotator struct {
	client   *vault.Client
	strategy Strategy
}

func NewRotator(client *vault.Client, strategy Strategy) *Rotator {
	return &Rotator{
		client:   client,
		strategy: strategy,
	}
}

type RotationResult struct {
	Path      string
	Key       string
	OldValue  string
	NewValue  string
	RotatedAt time.Time
}

func (r *Rotator) Rotate(path, key string) (*RotationResult, error) {
	current, err := r.client.ReadSecret(path)
	if err != nil {
		return nil, fmt.Errorf("reading current secret: %w", err)
	}

	oldValue := ""
	if current != nil && current.Data != nil {
		if v, ok := current.Data[key]; ok {
			oldValue = fmt.Sprintf("%v", v)
		}
	}

	newValue, err := r.generate()
	if err != nil {
		return nil, fmt.Errorf("generating new secret: %w", err)
	}

	data := make(map[string]interface{})
	if current != nil && current.Data != nil {
		for k, v := range current.Data {
			data[k] = v
		}
	}
	data[key] = newValue

	if err := r.client.WriteSecret(path, data); err != nil {
		return nil, fmt.Errorf("writing rotated secret: %w", err)
	}

	return &RotationResult{
		Path:      path,
		Key:       key,
		OldValue:  oldValue,
		NewValue:  newValue,
		RotatedAt: time.Now(),
	}, nil
}

func (r *Rotator) generate() (string, error) {
	switch r.strategy {
	case StrategyRandomHex:
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		return hex.EncodeToString(b), nil
	case StrategyUUID:
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		b[6] = (b[6] & 0x0f) | 0x40
		b[8] = (b[8] & 0x3f) | 0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
	default:
		return "", fmt.Errorf("unknown strategy: %s", r.strategy)
	}
}
