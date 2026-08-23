package fasttemplate

type TYPEFasttemplateOwnedCache struct{ values map[string][]byte }
func NEWFasttemplateOwnedCache()*TYPEFasttemplateOwnedCache{return &TYPEFasttemplateOwnedCache{values:map[string][]byte{}}}
func (c *TYPEFasttemplateOwnedCache) Put(k string,v []byte){c.values[k]=append([]byte(nil),v...)}
func (c *TYPEFasttemplateOwnedCache) Get(k string)[]byte{
	v,ok:=c.values[k];if !ok{return nil}
	return append([]byte(nil),v...)
}
