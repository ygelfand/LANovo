package update

import (
	"context"

	"github.com/ygelfand/libcountertop/pkg/network/releases"
)

type Channel int

const (
	// GitHub's "latest" excludes prereleases.
	Stable Channel = iota

	Dev
)

const Official = "https://github.com/ygelfand/LANovo"

func (c Channel) Label() string {
	if c == Dev {
		return "dev"
	}
	return "stable"
}

// api.github.com allows sixty unauthenticated requests an hour per address.
func (c Channel) Manifest(ctx context.Context) (string, error) {
	if c != Dev {
		return Official + "/releases/latest/download/manifest.json", nil
	}
	tag, err := releases.Newest(ctx, Official)
	if err != nil {
		return "", err
	}
	return releases.Manifest(Official, tag), nil
}

func Channels() []Channel { return []Channel{Stable, Dev} }
