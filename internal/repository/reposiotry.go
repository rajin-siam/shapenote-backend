package repository

import "shapenote-backend/internal/model"

// This is a Go "interface" — it doesn't say HOW to store data,
// only WHAT operations must exist. Any type that implements all
// these methods "satisfies" this interface — whether it's backed
// by a map (today) or a real database (Phase 3).
type PageRepository interface {
	ListPages() ([]model.Page, error)
	CreatePage(page model.Page) error
	GetPage(id string) (model.PageWithBlocks, error)
	SaveBlocks(pageID string, blocks []model.Block) error
	DeletePage(id string) error
}