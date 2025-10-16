package database

import (
	"github.com/dgraph-io/badger"
)

// DB is a wrapper around the BadgerDB instance.
type DB struct {
	db *badger.DB
}

// New creates a new DB instance.
func New(path string) (*DB, error) {
	opts := badger.DefaultOptions(path)
	db, err := badger.Open(opts)
	if err != nil {
		return nil, err
	}
	return &DB{db: db}, nil
}

// Close closes the database.
func (d *DB) Close() error {
	return d.db.Close()
}

// Set stores a key-value pair in the database.
func (d *DB) Set(key, value []byte) error {
	return d.db.Update(func(txn *badger.Txn) error {
		return txn.Set(key, value)
	})
}

// Get retrieves a value from the database.
func (d *DB) Get(key []byte) ([]byte, error) {
	var value []byte
	err := d.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			value = append([]byte{}, val...)
			return nil
		})
	})
	return value, err
}

// View performs a read-only transaction on the database.
func (d *DB) View(fn func(txn *badger.Txn) error) error {
	return d.db.View(fn)
}
