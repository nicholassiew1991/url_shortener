package services

import (
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories/entities"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services/linkcodegenerators"
)

type LinkService interface {
	Create(url string) (*entities.Link, error)
}

type defaultLinkService struct {
	linkRepository repositories.LinkRepository
}

func NewLinkSerice(linkRepository repositories.LinkRepository) LinkService {
	return &defaultLinkService{
		linkRepository: linkRepository,
	}
}

func (s *defaultLinkService) Create(url string) (*entities.Link, error) {
	code := linkcodegenerators.Generate(7)
	link := entities.NewLink(code, url)
	return s.linkRepository.CreateLink(link)
}
