package output

import (
	"encoding/json"
	"fmt"
	"io"
)

func JSON(w io.Writer, value json.RawMessage, compact bool) error {
	if compact {
		_, err := fmt.Fprintln(w, string(value))
		return err
	}
	var decoded any
	if err := json.Unmarshal(value, &decoded); err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(decoded)
}
