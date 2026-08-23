package fasttemplate

import (
	"path"
)

func fasttemplatePortablePath(base,name string) string {
	if base=="" { return path.Clean("/"+name) }
	return path.Join(base,name)
}
