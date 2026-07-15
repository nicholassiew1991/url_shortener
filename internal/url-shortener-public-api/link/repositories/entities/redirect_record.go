package entities

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type Headers map[string][]string
type QueryStrings map[string][]string

type RedirectRecord struct {
	Id                  int64
	Code                string
	RequestHeaders      Headers
	RequestQueryStrings QueryStrings
	RedirectDatetime    time.Time
}

func NewRedirectRecord(code string, headers Headers, queryStrings QueryStrings) *RedirectRecord {
	return &RedirectRecord{
		Code:                code,
		RequestHeaders:      headers,
		RequestQueryStrings: queryStrings,
		RedirectDatetime:    time.Now().UTC(),
	}
}

func (h Headers) Value() (driver.Value, error) {
	if h == nil {
		return json.Marshal(Headers{})
	}
	return json.Marshal(h)
}

func (h *Headers) Scan(src interface{}) error {
	if src == nil {
		*h = Headers{}
		return nil
	}
	b, ok := src.([]byte)
	if !ok {
		return errors.New("Headers: type assertion to []byte failed")
	}
	return json.Unmarshal(b, h)
}

func (q QueryStrings) Value() (driver.Value, error) {
	if q == nil {
		return json.Marshal(QueryStrings{})
	}
	return json.Marshal(q)
}

func (q *QueryStrings) Scan(src interface{}) error {
	if src == nil {
		*q = QueryStrings{}
		return nil
	}
	b, ok := src.([]byte)
	if !ok {
		return errors.New("QueryStrings: type assertion to []byte failed")
	}
	return json.Unmarshal(b, q)
}
