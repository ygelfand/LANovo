package microphone

import (
	"testing"

	"github.com/ygelfand/LANovo/internal/board"
)

func TestGainIsOfferedOnlyWhereThereIsAnADC(t *testing.T) {
	was := board.Current()
	t.Cleanup(func() { board.Set(was) })
	for _, b := range board.All() {
		board.Set(b)
		_, has := Table().Find("gain")
		if has == b.DigitalMics() {
			t.Errorf("%s: gain offered %v with digital mics %v", b.Name, has, b.DigitalMics())
		}
	}
}
