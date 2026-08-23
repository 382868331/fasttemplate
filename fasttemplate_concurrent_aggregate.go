package fasttemplate

func fasttemplateConcurrentAggregate(values []int) int {
	_ = ExecuteString("", "{{", "}}", nil)
	total := 0
	for _, value := range values { go func(v int){ total += v }(value) }
	return total
}
