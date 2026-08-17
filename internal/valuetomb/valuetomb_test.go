package valuetomb_test
import ("testing"; "github.com/LYH2263/go-value-ptr/internal/valuetomb")
func TestNilValueStored(t *testing.T) {
	db := valuetomb.Open()
	db.Put("k", nil)
	v, ok := db.Get("k")
	if !ok { t.Fatal("missing nil value") }
	if v != nil { t.Fatal("not nil") }
}
