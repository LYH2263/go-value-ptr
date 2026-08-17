package valuetomb
type DB struct { data map[string][]byte }
func Open() *DB { return &DB{data: map[string][]byte{}} }
func (d *DB) Put(key string, val []byte) {
	if val == nil { delete(d.data, key); return }
	d.data[key] = val
}
func (d *DB) Get(key string) ([]byte, bool) {
	v, ok := d.data[key]
	return v, ok
}
