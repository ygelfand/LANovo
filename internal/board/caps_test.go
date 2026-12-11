package board

import (
	"slices"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/build/native"
)

func TestEveryBoardNamesABuildableNativeAPI(t *testing.T) {
	for _, b := range boards {
		if !slices.Contains(native.APIs, b.NativeAPI) {
			t.Errorf("%s wants native API %d, which the helpers do not build for",
				b.Name, b.NativeAPI)
		}
	}
}

func TestSecureVideo(t *testing.T) {
	tests := []struct {
		board Board
		want  bool
	}{
		{Blueberry, true},
		{Opal, true},
		{Ivy, true},
		{Penghu, false},
		{Helios, false},
		{Board{}, false},
	}
	for _, tt := range tests {
		if got := tt.board.Has(SecureVideo); got != tt.want {
			t.Errorf("%s.Has(SecureVideo) = %v, want %v", tt.board.Name, got, tt.want)
		}
	}
	for _, b := range []Board{Blueberry, Opal, Ivy, Penghu} {
		if !b.Has(Camera) {
			t.Errorf("%s has no camera", b.Name)
		}
	}
	if Cube.Has(Camera) {
		t.Error("cube has a camera")
	}
	if !Penghu.Has(0) {
		t.Errorf("Penghu.Has(0) = false, want true")
	}
}

func TestOnlyTheClockHasADock(t *testing.T) {
	for _, b := range boards {
		if got, want := b.Has(Dock), b.Name == "helios"; got != want {
			t.Errorf("%s.Has(Dock) = %v, want %v", b.Name, got, want)
		}
	}
}
