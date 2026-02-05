package generators

import (
	"bytes"
	"encoding/json"
	"fmt"

	"joshuamURD/autorsha/controller"
	"joshuamURD/autorsha/models"
)

// Ensure RSHAGenerator implements the controller.Generator interface.
var _ controller.Generator = (*RSHAGenerator)(nil)

// RSHAGenerator is a simple implementation of the Generator interface.
// For now it renders the RSHAContext as JSON. This can later be replaced
// with real document generation (e.g. DOCX, PDF) without changing callers.
type RSHAGenerator struct{}

func NewRSHAGenerator() *RSHAGenerator {
	return &RSHAGenerator{}
}

// Generate expects a single argument of type models.RSHAContext and
// returns a serialized representation of that context.
func (g *RSHAGenerator) Generate(data ...any) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("no data provided to RSHAGenerator")
	}

	ctx, ok := data[0].(models.RSHAContext)
	if !ok {
		return nil, fmt.Errorf("RSHAGenerator expected models.RSHAContext, got %T", data[0])
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")

	if err := enc.Encode(ctx); err != nil {
		return nil, fmt.Errorf("failed to encode RSHA context: %w", err)
	}

	return buf.Bytes(), nil
}

