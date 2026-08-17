package valuetomb
type DB struct { data map[string][]byte; deleted map[string]bool }
func Open() *DB { return &DB{data: map[string][]byte{}, deleted: map[string]bool{}} }
func (d *DB) Put(key string, val []byte) {
	delete(d.deleted, key)
	d.data[key] = val
}
func (d *DB) Delete(key string) { delete(d.data, key); d.deleted[key] = true }
func (d *DB) Get(key string) ([]byte, bool) {
	if d.deleted[key] { return nil, false }
	v, ok := d.data[key]
	return v, ok
}
