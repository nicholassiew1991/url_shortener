package repositories

import (
	"database/sql"

	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories/entities"
)

type RedirectRecordRepository interface {
	CreateRecord(record *entities.RedirectRecord) (*entities.RedirectRecord, error)
}

type defaultRedirectRecordRepository struct {
	db *sql.DB
}

func NewRedirectRecordRepository(db *sql.DB) RedirectRecordRepository {
	return &defaultRedirectRecordRepository{
		db: db,
	}
}

func (r *defaultRedirectRecordRepository) CreateRecord(record *entities.RedirectRecord) (*entities.RedirectRecord, error) {

	sql := "INSERT INTO redirect_records (code, request_headers, request_query_strings, redirect_datetime) VALUES ($1, $2, $3, $4) RETURNING id"

	if err := r.db.QueryRow(sql, record.Code, record.RequestHeaders, record.RequestQueryStrings, record.RedirectDatetime).Scan(&record.Id); err != nil {
		return nil, err
	}

	return record, nil
}
