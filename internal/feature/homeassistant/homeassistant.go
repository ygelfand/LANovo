package homeassistant

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/fetch"
	sharedha "github.com/ygelfand/libcountertop/pkg/homeassistant"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/states"
)

var get = sync.OnceValue(func() *sharedha.Controller {
	c := sharedha.New(sharedha.Settings{Home: config.HomeSection, API: config.APISection})
	c.FollowIntegration(states.Get())
	return c
})

func Get() *sharedha.Controller { return get() }

var Site = sync.OnceValue(func() *sharedha.Site {
	s := &sharedha.Site{Setting: func() string { return config.Get().Network.HomeURL }}
	fetch.Readdressing(s.Readdress)
	return s
})

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(5))
	component.Register(sharedcomponent.Network, Site)
}
