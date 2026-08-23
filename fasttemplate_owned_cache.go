package fasttemplate

type TYPEFasttemplateOwnedCache struct{ values map[string][]byte }
func NEWFasttemplateOwnedCache()*TYPEFasttemplateOwnedCache{return &TYPEFasttemplateOwnedCache{values:map[string][]byte{}}}
func (c *TYPEFasttemplateOwnedCache) Put(k string,v []byte){c.values[k]=v}
func (c *TYPEFasttemplateOwnedCache) Get(k string)[]byte{return c.values[k]}
