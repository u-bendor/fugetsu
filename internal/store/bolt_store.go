package store

import (
	"bytes"
	"encoding/gob"
	"errors"
	"time"

	bolt "go.etcd.io/bbolt"
)

var bucketReceipts = []byte("stealth_receipts")

// StealthReceipt stores minimal on-chain deposit/redemption metadata in compact gob binary format.
type StealthReceipt struct {
	TxHash         string
	StealthAddress string
	ViewTag        byte
	NetHardWei     string
	SharesWei      string
	TimestampUnix  int64
}

// BoltStore wraps an embedded bbolt file handle with bounded memory footprint.
type BoltStore struct {
	db *bolt.DB
}

// Open opens or initializes the local bbolt file with strict 0600 permissions and 2s lock timeout.
func Open(path string) (*BoltStore, error) {
	db, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 2 * time.Second})
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		_, bErr := tx.CreateBucketIfNotExists(bucketReceipts)
		return bErr
	})
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &BoltStore{db: db}, nil
}

// Close safely flushes and closes the bbolt file descriptor.
func (s *BoltStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// PutReceipt encodes a single StealthReceipt via encoding/gob and writes it atomically.
func (s *BoltStore) PutReceipt(r StealthReceipt) error {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(r); err != nil {
		return err
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketReceipts)
		if b == nil {
			return errors.New("bucket not initialized")
		}
		return b.Put([]byte(r.TxHash), buf.Bytes())
	})
}

// StreamReceipts iterates over stored receipts via a bbolt cursor without allocating a slice of all records.
func (s *BoltStore) StreamReceipts(fn func(r StealthReceipt) error) error {
	return s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketReceipts)
		if b == nil {
			return errors.New("bucket not initialized")
		}
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var rec StealthReceipt
			if err := gob.NewDecoder(bytes.NewReader(v)).Decode(&rec); err != nil {
				return err
			}
			if err := fn(rec); err != nil {
				return err
			}
		}
		return nil
	})
}
