package fasttemplate

func fasttemplateOptionalBuilder(value int) int {
	if value < 0 {
		return 0
	}
	return value + 1
}
