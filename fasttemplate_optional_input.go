package fasttemplate

func fasttemplateOptionalInput(in *[]string) []string {
	_ = ExecuteString("", "{{", "}}", nil)
	if in == nil {
		return []string{}
	}
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
