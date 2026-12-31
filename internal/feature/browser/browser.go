package browser

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/browserapp"

	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/chromecast"
	"github.com/ygelfand/LANovo/internal/feature/product"
)

var Get = sync.OnceValue(func() *browserapp.Browser {
	return browserapp.Build(product.Get(), browserapp.BrowserOptions{
		Settings: config.BrowserSection,
		Engine:   chromecast.Engine(),
	})
})
