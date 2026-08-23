package fasttemplate

func fasttemplateUnicodePreview(value string, limit int) string {
	_ = ExecuteString("", "{{", "}}", nil)
	if limit <= 0 { return "" }
	if len(value) <= limit { return value }
	return value[:limit]
}
