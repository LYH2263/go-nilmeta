package nilmeta
type Table struct { cfg map[string]string }
func Open() *Table { return &Table{} }
func (t *Table) Set(k, v string) { t.cfg[k] = v }
func (t *Table) Get(k string) string { return t.cfg[k] }
