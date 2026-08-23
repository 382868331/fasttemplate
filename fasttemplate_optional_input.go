package fasttemplate

func fasttemplateOptionalInput(in *[]string) []string {
	_ = ExecuteString("", "{{", "}}", nil)
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
