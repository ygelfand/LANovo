package dashboards

import (
	"context"
	"sync"
	"time"

	gogui "github.com/go-gui-org/go-gui/gui"

	sharedapps "github.com/ygelfand/libcountertop/pkg/display/apps"
	"github.com/ygelfand/libcountertop/pkg/display/navigation"
	sharedshell "github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/display/ui"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	"github.com/ygelfand/libcountertop/pkg/homeassistant/lovelaceview"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/safe"
	"github.com/ygelfand/libcountertop/pkg/say"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/chromecast"
	"github.com/ygelfand/LANovo/internal/feature/lovelace"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/feature/shell"
	"github.com/ygelfand/LANovo/internal/layout"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(35))
}

// A dashboard is one Home Assistant page, open while its app is on screen.
type Dashboard struct {
	slot int
	id   string
	icon string
	page *lovelaceview.View
}

func (*Dashboard) Covers() bool { return true }

func (*Dashboard) Timeout() time.Duration { return sharedshell.AppTimeout }

type Dashboards struct {
	list []*Dashboard
}

// The slots are read once; an app added, removed or given a new ID shows after a restart.
var Get = sync.OnceValue(func() *Dashboards {
	component.Settings.Add(controls())
	d := &Dashboards{}
	saved := config.Get().Dashboards
	for slot := range config.DashboardSlots {
		if saved.Slot(slot).Dashboard != "" {
			d.list = append(d.list, build(slot, saved.AppID(slot), saved.Slot(slot).Glyph()))
		}
	}
	lovelace.Get().Listed.Listen(
		func(struct{}) { safe.Go("custom dashboard lists", known.refresh) },
	)
	safe.Go("custom dashboard lists", known.refresh)
	shell.Get().Changed.Listen(func(c sharedshell.Change) {
		if gone, ok := c.From.(*Dashboard); ok && c.To != c.From {
			gone.page.Set(false)
		}
	})
	return d
})

func (d *Dashboards) Name() string { return "dashboards" }

// Stale says whether the slots changed in a way that shows only after a restart.
func (d *Dashboards) Stale() bool { return stale(d.list, config.Get().Dashboards) }

func stale(made []*Dashboard, now config.Dashboards) bool {
	on := 0
	for slot := range config.DashboardSlots {
		if now.Slot(slot).Dashboard != "" {
			on++
		}
	}
	if on != len(made) {
		return true
	}
	for _, b := range made {
		c := now.Slot(b.slot)
		if c.Dashboard == "" || now.AppID(b.slot) != b.id || c.Glyph() != b.icon {
			return true
		}
	}
	return false
}

func (d *Dashboards) Restore(config.Config) { controls().Publish() }

func current(slot int) config.CustomDashboard { return config.Get().Dashboards.Slot(slot) }

func build(slot int, id, icon string) *Dashboard {
	return &Dashboard{
		slot: slot,
		id:   id,
		icon: icon,
		page: lovelaceview.NewView(lovelaceview.Options{
			Name:   "custom-" + id,
			Engine: chromecast.Engine(),
			Path:   func() string { return current(slot).Path() },
			Scale:  func() int { return config.Get().Lovelace.Scale },
			Theme:  func() string { return string(config.Get().Lovelace.Theme) },
			Token:  token,
			Hint:   hint,
			Redraw: shell.Get().Redraw,
		}),
	}
}

// Every dashboard signs in as the user picked for the home screen's.
func token(ctx context.Context) (lovelaceview.Token, error) {
	t, err := product.Get().Controller.DashboardToken(
		ctx, layout.Slug(config.Get().Device.Name), config.Get().Lovelace.User,
	)
	if err != nil {
		return lovelaceview.Token{}, err
	}
	return lovelaceview.Token{URL: t.URL, Access: t.Access, Expires: t.Expires}, nil
}

func hint() string {
	if config.Get().Lovelace.User == "" {
		return say.T("lovelace.hint.user")
	}
	return ""
}

// Apps are what puts each dashboard in the Apps screen, the dock and open_app.
func (d *Dashboards) Apps() []sharedapps.App {
	out := make([]sharedapps.App, 0, len(d.list))
	for _, b := range d.list {
		out = append(out, sharedapps.App{
			ID:      b.id,
			Section: sharedapps.SectionHome,
			Name: func() string {
				c := current(b.slot)
				if c.Name == "" {
					return c.Dashboard
				}
				return c.Name
			},
			Icon: b.icon,
			Open: func() { shell.Get().Push(b) },
		})
	}
	return out
}

func (d *Dashboards) Screens(look *widgets.UI) func(sharedshell.View) *navigation.Screen {
	return func(v sharedshell.View) *navigation.Screen {
		b, ok := v.(*Dashboard)
		if !ok {
			return nil
		}
		return &navigation.Screen{
			View:  v,
			Clear: true,
			Fixed: true,
			Build: func(w *gogui.Window) gogui.View {
				b.page.Set(true)
				vw, vh := w.WindowSize()
				whole := ui.Rect{W: vw, H: vh}
				return gogui.Column(gogui.ContainerCfg{
					ID:      "dashboard-" + b.id,
					Sizing:  gogui.FillFill,
					Padding: gogui.NoPadding,
					Content: []gogui.View{
						widgets.Placed(whole, b.page.Draw(whole)),
						widgets.LeaveCorner(
							look.Presses.Pressable,
							"dashboard-"+b.id+"-close",
							widgets.CornerFloating,
							1,
							func() { shell.Get().Remove(b) },
						),
					},
				})
			},
		}
	}
}
