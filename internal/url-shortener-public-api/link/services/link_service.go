package services

import (
	"errors"
	"log/slog"
	"sync"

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
	CreateRedirectRecord(code string, headers map[string][]string, queryStrings map[string][]string)
}

type defaultLinkService struct {
	linkRepository           repositories.LinkRepository
	redirectRecordRepository repositories.RedirectRecordRepository
	wgRedirectRecord         *sync.WaitGroup
	logger                   *slog.Logger
}

func NewLinkSerice(linkRepository repositories.LinkRepository, redirectRecordRepository repositories.RedirectRecordRepository, wgRedirectRecord *sync.WaitGroup, logger *slog.Logger) LinkService {
	return &defaultLinkService{
		linkRepository:           linkRepository,
		redirectRecordRepository: redirectRecordRepository,
		wgRedirectRecord:         wgRedirectRecord,
		logger:                   logger,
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

func (s *defaultLinkService) CreateRedirectRecord(code string, headers map[string][]string, queryStrings map[string][]string) {
	s.wgRedirectRecord.Go(func() {
		record := entities.NewRedirectRecord(code, headers, queryStrings)
		if _, err := s.redirectRecordRepository.CreateRecord(record); err != nil {
			s.logger.Warn("Failed to Create Redirect Record.", "error", err)
		}
	})
}
