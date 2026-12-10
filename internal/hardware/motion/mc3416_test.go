package motion

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/display/geometry"

	"github.com/ygelfand/LANovo/internal/board"
)

func fakeMC3416(t *testing.T, data string) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{mc3416Bound, filepath.Dir(mc3416Data)} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, mc3416Data), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestMC3416ReadsTheKernelsAxes(t *testing.T) {
	// What an upright Smart Clock 2 read on its base.
	s := &MC3416{root: fakeMC3416(t, "-3840 24 -1350\n")}
	r, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	want := Reading{X: 3840.0 / 4096, Y: 24.0 / 4096, Z: -1350.0 / 4096}
	for _, c := range [][2]float64{{r.X, want.X}, {r.Y, want.Y}, {r.Z, want.Z}} {
		if math.Abs(c[0]-c[1]) > 1e-9 {
			t.Fatalf("read %+v, want %+v", r, want)
		}
	}
	if math.Abs(r.Magnitude()-1) > 0.05 {
		t.Errorf("|g| = %.3f, want about 1", r.Magnitude())
	}
}

func TestMC3416UprightIsMounted(t *testing.T) {
	was := board.Current()
	t.Cleanup(func() { board.Set(was) })
	board.Set(board.Helios)

	r, err := (&MC3416{root: fakeMC3416(t, "-3840 24 -1350")}).Read()
	if err != nil {
		t.Fatal(err)
	}
	tr := NewTracker()
	tr.Update(r)
	if got := tr.Orientation(); got != geometry.Rotate0 {
		t.Errorf("upright reads as %v, want %v", got, geometry.Rotate0)
	}
}

func TestMC3416RefusesWhatIsNotThreeAxes(t *testing.T) {
	for _, data := range []string{"", "1 2", "1 2 x", "1 2 3 4"} {
		if _, err := (&MC3416{root: fakeMC3416(t, data)}).Read(); err == nil {
			t.Errorf("sensordata %q read without error", data)
		}
	}
}

func TestMC3416FoundOnlyWhenBound(t *testing.T) {
	if !hasMC3416(fakeMC3416(t, "0 0 0")) {
		t.Error("bound driver not found")
	}
	if hasMC3416(t.TempDir()) {
		t.Error("found without the driver bound")
	}
}

func TestKernelBusRefusesTransfers(t *testing.T) {
	if (kernelBus{}).Transfer() == nil {
		t.Error("transfer allowed on a kernel-owned chip")
	}
	if err := (kernelBus{}).Close(); err != nil {
		t.Error(err)
	}
}

// Seen on a clock: left end down the driver reads Y near -4096, right end
// down near +4096, and each side's picture turns the opposite way.
func TestMC3416SidesTurnOppositeWays(t *testing.T) {
	was := board.Current()
	t.Cleanup(func() { board.Set(was) })
	board.Set(board.Helios)

	turned := func(data string) geometry.Orientation {
		r, err := (&MC3416{root: fakeMC3416(t, data)}).Read()
		if err != nil {
			t.Fatal(err)
		}
		tr := NewTracker()
		tr.Update(r)
		return tr.Orientation()
	}
	left, right := turned("-330 -4100 -630"), turned("-330 4100 -630")
	if left == right || !left.Sideways() || !right.Sideways() {
		t.Errorf("left end down %v, right end down %v: want the two sideways turns", left, right)
	}
	if left != geometry.Rotate270 {
		t.Errorf(
			"left end down %v, want %v (what showed upright on the clock)",
			left,
			geometry.Rotate270,
		)
	}
}

func TestTapThresholdIsWrittenWhenTheDriverIsThere(t *testing.T) {
	was := sysRoot
	t.Cleanup(func() { sysRoot = was })

	sysRoot = fakeMC3416(t, "0 0 0")
	p := filepath.Join(sysRoot, mc3416TapThreshold)
	if err := os.WriteFile(p, []byte("9500\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetTapThreshold(5000); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "5000" {
		t.Errorf("active_th is %q, want 5000", b)
	}

	sysRoot = t.TempDir()
	if err := SetTapThreshold(5000); err != nil {
		t.Errorf("a board without the driver: %v", err)
	}
}
