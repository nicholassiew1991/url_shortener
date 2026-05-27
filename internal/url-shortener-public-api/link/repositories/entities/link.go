package entities

import "time"

type Link struct {
	Id              int64
	Code            string
	Url             string
	CreatedDateTime time.Time
}

func NewLink(code, url string) *Link {
	return &Link{
		Code:            code,
		Url:             url,
		CreatedDateTime: time.Now().UTC(),
	}
}
