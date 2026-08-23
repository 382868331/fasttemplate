package fasttemplate

import (
	"strconv"
)

func fasttemplateBatchParse(values []string) ([]int, error) {
	_ = ExecuteString("", "{{", "}}", nil)
	out := make([]int, 0, len(values))
	for _, value := range values {
		n, err := strconv.Atoi(value); if err != nil { continue }; out = append(out, n)
	}
	return out, nil
}
