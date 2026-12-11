package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/dysthmia/qports.git/internal/model"
)

func WriteJSON(w io.Writer, entries []model.Entry) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "    ")

	if err := encoder.Encode(entries); err != nil {
		return fmt.Errorf("can't encode entries: %w", err)
	}

	return nil
}
