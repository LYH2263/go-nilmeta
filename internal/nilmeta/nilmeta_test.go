package nilmeta_test
import ("testing"; "github.com/LYH2263/go-nilmeta/internal/nilmeta")
func TestOpenEmptySet(t *testing.T) {
	tbl := nilmeta.Open()
	tbl.Set("k", "v")
	if tbl.Get("k") != "v" { t.Fatal("missing") }
}
