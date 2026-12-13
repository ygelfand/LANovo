package update

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/ygelfand/libcountertop/pkg/network/releases"
)

// Source is where the custom channel looks: a GitHub repository's releases, or one manifest.
type Source struct {
	Repo     string
	Manifest string
}

var slug = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// ParseSource takes owner/name, a github.com repository address, or a manifest's address.
func ParseSource(raw string) (Source, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Source{}, errors.New("update: the custom channel has no source set")
	}
	if slug.MatchString(raw) {
		return Source{Repo: github(raw)}, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return Source{}, fmt.Errorf("update: %q is not an address: %w", raw, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Source{}, fmt.Errorf(
			"update: %q is neither owner/name nor an http or https address", raw)
	}
	if host := strings.TrimPrefix(u.Host, "www."); host == "github.com" {
		if path := strings.Trim(u.Path, "/"); slug.MatchString(path) {
			return Source{Repo: github(path)}, nil
		}
	}
	return Source{Manifest: raw}, nil
}

func github(path string) string { return "https://github.com/" + strings.TrimSuffix(path, ".git") }

// Fetch reads the newest release's manifest, prereleases included, or the one manifest.
func (s Source) Fetch(ctx context.Context) (Manifest, error) {
	ctx, cancel := context.WithTimeout(ctx, manifestTimeout)
	defer cancel()
	if s.Repo == "" {
		return fetch(ctx, s.Manifest)
	}
	tag, err := releases.Newest(ctx, s.Repo)
	if err != nil {
		return Manifest{}, err
	}
	return fetch(ctx, releases.Manifest(s.Repo, tag))
}
