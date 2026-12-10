package light

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func fakeSTK(t *testing.T, als, ps string) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range []struct{ path, data string }{
		{filepath.Join(stkBound, "name"), "stk3x1x\n"},
		{filepath.Join(stkAlsPs, "als"), als},
		{filepath.Join(stkAlsPs, "ps"), ps},
		{filepath.Join(stkAlsCtl, "alsbatch"), ""},
		{filepath.Join(stkAlsCtl, "alsactive"), ""},
		{filepath.Join(stkPsCtl, "psactive"), ""},
	} {
		p := filepath.Join(root, f.path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func readFake(t *testing.T, root, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTheSTK3x1xIsTurnedOnReadAndLeftOn(t *testing.T) {
	root := fakeSTK(t, "50\n", "337\n")
	if !hasSTK3x1x(root) {
		t.Fatal("the bound stk3x1x is not found")
	}
	s, err := AttachSTK3x1x(root)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		filepath.Join(stkAlsCtl, "alsbatch"):  stkALSBatch,
		filepath.Join(stkAlsCtl, "alsactive"): stkALSOn,
		filepath.Join(stkPsCtl, "psactive"):   stkPSOn,
	} {
		if got := readFake(t, root, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}

	if lux, err := s.Lux(); err != nil || math.Abs(lux-110) > 1e-9 {
		t.Errorf("Lux() = %v, %v; want 110 lux for 50 counts", lux, err)
	}
	if near, err := s.Proximity(); err != nil || near != 337 {
		t.Errorf("Proximity() = %v, %v; want 337", near, err)
	}

	if err := (kernelBus{s}).Close(); err != nil {
		t.Fatal(err)
	}
	if got := readFake(t, root, filepath.Join(stkAlsCtl, "alsactive")); got != stkALSOn {
		t.Errorf("closing turned the light to %q; another opener still reads it", got)
	}
	if got := readFake(t, root, filepath.Join(stkPsCtl, "psactive")); got != stkPSOn {
		t.Errorf("closing turned proximity to %q; another opener still reads it", got)
	}
}

func TestNoSTK3x1xWhereTheDriverIsNotBound(t *testing.T) {
	if hasSTK3x1x(t.TempDir()) {
		t.Error("found an stk3x1x in an empty tree")
	}
}

func TestTheKernelOwnedBusRefusesTransfers(t *testing.T) {
	if err := (kernelBus{&STK3x1x{root: t.TempDir()}}).Transfer(); err == nil {
		t.Error("a transfer on the kernel's sensor succeeded")
	}
}
