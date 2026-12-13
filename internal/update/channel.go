package update

import (
	"context"
	"errors"

	"github.com/ygelfand/libcountertop/pkg/network/releases"
)

type Channel int

const (
	// GitHub's "latest" excludes prereleases.
	Stable Channel = iota

	Dev

	// Custom follows a source the owner sets, see Source.
	Custom
)

// Official is where Stable and Dev come from.
const Official = "https://github.com/ygelfand/LANovo"

func (c Channel) Label() string {
	switch c {
	case Dev:
		return "dev"
	case Custom:
		return "custom"
	}
	return "stable"
}

// api.github.com allows sixty unauthenticated requests an hour per address.
func (c Channel) Manifest(ctx context.Context) (string, error) {
	if c == Custom {
		return "", errCustom
	}
	if c != Dev {
		return Official + "/releases/latest/download/manifest.json", nil
	}
	tag, err := releases.Newest(ctx, Official)
	if err != nil {
		return "", err
	}
	return releases.Manifest(Official, tag), nil
}

func Channels() []Channel { return []Channel{Stable, Dev, Custom} }

var errCustom = errors.New("update: the custom channel reads its own source, see Source")
