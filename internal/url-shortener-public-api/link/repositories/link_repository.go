package repositories

import (
	"database/sql"

	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories/entities"
)

type LinkRepository interface {
	FindByCode(code string) *entities.Link
	CreateLink(link *entities.Link) (*entities.Link, error)
}

type defaultLinkRepository struct {
	db *sql.DB
}

func NewLinkRepository(db *sql.DB) LinkRepository {
	return &defaultLinkRepository{
		db: db,
	}
}

func (r *defaultLinkRepository) FindByCode(code string) *entities.Link {

	sql := "SELECT id, code, url, created_datetime FROM links WHERE code=$1"

	link := &entities.Link{}

	if err := r.db.QueryRow(sql, code).Scan(&link.Id, &link.Code, &link.Url, &link.CreatedDateTime); err != nil {
		return nil
	}

	return link
}

func (r *defaultLinkRepository) CreateLink(link *entities.Link) (*entities.Link, error) {

	sql := "INSERT INTO links (code, url, created_datetime) VALUES ($1, $2, $3) RETURNING id"

	if err := r.db.QueryRow(sql, link.Code, link.Url, link.CreatedDateTime).Scan(&link.Id); err != nil {
		return nil, err
	}

	return link, nil
}
