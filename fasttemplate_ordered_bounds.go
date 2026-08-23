package fasttemplate

func fasttemplateOrderedBounds(a,b int) (min,max int) {
	if a>b {
		return b,a
	}
	return a,b
}
