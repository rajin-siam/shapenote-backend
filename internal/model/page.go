package model

import "encoding/json"

type Page struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Block struct {
	ID       string          `json:"id"`
	PageID   string          `json:"pageId"`
	Type     string          `json:"type"`
	Content  json.RawMessage `json:"content"`
	Order    int             `json:"order"`
	ParentID *string         `json:"parentId"`
}

// PageWithBlocks is what GET /pages/:id returns — a page plus its content.
// It's a separate type from Page because Page alone (for the sidebar list)
// doesn't need to carry every block with it.
type PageWithBlocks struct {
	Page
	Blocks []Block `json:"blocks"`
}