package fasttemplate

import (
	"strconv"
)

// fasttemplateWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func fasttemplateWhitespaceParse(value string) (int,error) {
	return strconv.Atoi(value)
}
