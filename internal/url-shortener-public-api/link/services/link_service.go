package services

import (
	"errors"

	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories/entities"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services/linkcodegenerators"
)

var (
	ErrorLinkNotFound = errors.New("Link Not Found")
)

type LinkService interface {
	GetOriginalUrl(code string) (string, error)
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

func (s *defaultLinkService) GetOriginalUrl(code string) (string, error) {
	if link := s.linkRepository.FindByCode(code); link != nil {
		return link.Url, nil
	} else {
		return "", ErrorLinkNotFound
	}
}

func (s *defaultLinkService) Create(url string) (*entities.Link, error) {
	code := linkcodegenerators.Generate(7)
	link := entities.NewLink(code, url)
	return s.linkRepository.CreateLink(link)
}
