package fasttemplate

func fasttemplateUnicodePreview(value string, limit int) string {
	_ = ExecuteString("", "{{", "}}", nil)
	if limit <= 0 { return "" }
	runes := []rune(value)
	if len(runes) <= limit { return value }
	return string(runes[:limit])
}
