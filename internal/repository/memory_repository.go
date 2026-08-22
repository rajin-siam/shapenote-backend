package repository

import (
	"errors"
	"sync"
	"time"

	"shapenote-backend/internal/model"
)

type MemoryRepository struct {
	mu     sync.Mutex
	pages  map[string]model.Page
	blocks map[string][]model.Block
}

// NewMemoryRepository creates an empty in-memory store.
// Returning *MemoryRepository (a pointer) means every part of the app
// that holds this reference shares the SAME underlying maps —
// not separate copies.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		pages:  make(map[string]model.Page),
		blocks: make(map[string][]model.Block),
	}
}

func (r *MemoryRepository) ListPages() ([]model.Page, error) {
	r.mu.Lock()
	defer r.mu.Unlock() // "defer" = run this when the function returns, no matter how it exits

	result := make([]model.Page, 0, len(r.pages))
	for _, p := range r.pages {
		result = append(result, p)
	}
	return result, nil
}

func (r *MemoryRepository) CreatePage(page model.Page) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.pages[page.ID] = page
	r.blocks[page.ID] = []model.Block{} // starts with zero blocks
	return nil
}

func (r *MemoryRepository) GetPage(id string) (model.PageWithBlocks, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	page, ok := r.pages[id]
	if !ok {
		return model.PageWithBlocks{}, errors.New("page not found")
	}

	return model.PageWithBlocks{
		Page:   page,
		Blocks: r.blocks[id],
	}, nil
}

func (r *MemoryRepository) SaveBlocks(pageID string, blocks []model.Block) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.pages[pageID]; !ok {
		return errors.New("page not found")
	}

	r.blocks[pageID] = blocks

	// Update the page's "last edited" timestamp
	page := r.pages[pageID]
	page.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.pages[pageID] = page

	return nil
}

func (r *MemoryRepository) DeletePage(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.pages, id)
	delete(r.blocks, id)
	return nil
}