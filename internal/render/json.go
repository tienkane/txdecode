package render

import (
	"encoding/json"

	"github.com/tienkane/txdecode/internal/decode"
)

// JSON renders the result as indented JSON.
func JSON(res *decode.Result) ([]byte, error) {
	return json.MarshalIndent(res, "", "  ")
}
