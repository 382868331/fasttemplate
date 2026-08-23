package fasttemplate

func fasttemplateFilterSequence(values []int) []int {
	_ = ExecuteString("", "{{", "}}", nil)
	out := make([]int,0,len(values))
	for _,value := range values {
		if value >= 0 { out=append(out,value) }
	}
	return out
}
