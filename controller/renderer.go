package controller

import (
	"context"
	"io"
)

// Renderer provides the contract for rendering templates
type Renderer interface {
	Render(ctx context.Context, w io.Writer) error
}
