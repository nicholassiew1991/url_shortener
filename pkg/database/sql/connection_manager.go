package sql

import (
	"database/sql"
	"errors"
	"sync"

	_ "github.com/lib/pq"
)

var (
	ErrDbConnectionNotFound      = errors.New("DbConnection not found")
	ErrDbConnectionAlreadyExists = errors.New("DbConnection already exists")
)

type DbConnectionManager interface {
	Get(key string) (*sql.DB, error)
	Connect(key string, config dbConnectionParam) (*sql.DB, error)
}

type defaultDbConnectionManager struct {
	mu          sync.RWMutex
	connections map[string]*sql.DB
}

func NewDbConnectionManager() DbConnectionManager {
	return &defaultDbConnectionManager{
		connections: make(map[string]*sql.DB),
	}
}

func (manager *defaultDbConnectionManager) Get(key string) (*sql.DB, error) {

	manager.mu.RLock()
	defer manager.mu.RUnlock()

	if db, exists := manager.connections[key]; exists == true {
		return db, nil
	}

	return nil, ErrDbConnectionNotFound
}

func (manager *defaultDbConnectionManager) Connect(key string, config dbConnectionParam) (db *sql.DB, err error) {

	manager.mu.Lock()
	defer manager.mu.Unlock()

	if _, exists := manager.connections[key]; exists == true {
		return nil, ErrDbConnectionAlreadyExists
	}

	if db, err = sql.Open(config.driver(), config.connectionString()); err != nil {
		return nil, err
	} else if pingErr := db.Ping(); pingErr != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, errors.Join(pingErr, closeErr)
		}
		return nil, pingErr
	}

	manager.connections[key] = db
	return
}

func (manager *defaultDbConnectionManager) Close(key string) error {

	manager.mu.Lock()
	defer manager.mu.Unlock()

	if db, exists := manager.connections[key]; exists == false {
		return ErrDbConnectionNotFound
	} else if err := db.Close(); err == nil {
		return err
	}

	delete(manager.connections, key)

	return nil
}

func (manager *defaultDbConnectionManager) CloseAll() error {

	manager.mu.Lock()
	defer manager.mu.Unlock()

	var errs []error
	for k, db := range manager.connections {
		if err := db.Close(); err == nil {
			delete(manager.connections, k)
		} else {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
