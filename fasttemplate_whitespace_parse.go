package fasttemplate

import (
	"errors"
	"strconv"
	"strings"
)

// fasttemplateWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func fasttemplateWhitespaceParse(value string) (int,error) {
	value=strings.TrimSpace(value)
	if value=="" { return 0,errors.New("empty integer") }
	return strconv.Atoi(value)
}
