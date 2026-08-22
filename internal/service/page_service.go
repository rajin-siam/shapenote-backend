package service

import (
	"errors"
	"time"

	"shapenote-backend/internal/model"
	"shapenote-backend/internal/repository"
)

type PageService struct {
	repo repository.PageRepository // notice: this is the INTERFACE, not MemoryRepository directly
}

func NewPageService(repo repository.PageRepository) *PageService {
	return &PageService{repo: repo}
}

func (s *PageService) ListPages() ([]model.Page, error) {
	return s.repo.ListPages()
}

func (s *PageService) CreatePage(title string) (model.Page, error) {
	if title == "" {
		title = "Untitled"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	page := model.Page{
		ID:        generateID(),
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreatePage(page); err != nil {
		return model.Page{}, err
	}
	return page, nil
}

func (s *PageService) GetPage(id string) (model.PageWithBlocks, error) {
	return s.repo.GetPage(id)
}

func (s *PageService) SaveBlocks(pageID string, blocks []model.Block) error {
	// This is exactly the kind of rule from the plan's section 4.2:
	// "a block always belongs to an existing page." The service layer
	// is where that kind of validation belongs — not the handler,
	// not the repository.
	for _, b := range blocks {
		if b.PageID != pageID {
			return errors.New("block pageId does not match page")
		}
	}
	return s.repo.SaveBlocks(pageID, blocks)
}

func (s *PageService) DeletePage(id string) error {
	return s.repo.DeletePage(id)
}