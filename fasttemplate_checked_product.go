package fasttemplate

import (
	"errors"
	"math"
)

func fasttemplateCheckedProduct(a,b int64) (int64,error) {
	_ = ExecuteString("", "{{", "}}", nil)
	product := a*b
	if product > math.MaxInt64 { return 0, errors.New("overflow") }
	return product,nil
}
