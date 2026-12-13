package dashboards

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	mdi "github.com/ygelfand/libcountertop/pkg/display/icons"
	"github.com/ygelfand/libcountertop/pkg/homeassistant"
	"github.com/ygelfand/libcountertop/pkg/say"
	setting "github.com/ygelfand/libcountertop/pkg/settings"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/layout"
	"github.com/ygelfand/LANovo/internal/update"
)

type Setting = setting.Setting[config.Dashboards]

// The slots share the Home Assistant dashboard's domain, so the web page shows them beside it.
const domain = "lovelace"

const (
	nameMost  = 40
	listLimit = 20 * time.Second
)

// Restart opens the slots: apps are made as LANovo starts.
const (
	restart      = "custom_restart"
	restartGroup = setting.Group("Custom dashboards")
)

// icons are the ones offered for a slot, kept to those the display's font draws.
var icons = []string{
	"view-dashboard", "view-dashboard-variant", "home", "floor-plan", "sofa", "bed",
	"silverware-fork-knife", "stove", "fridge", "washing-machine", "shower", "garage",
	"door", "lock", "shield-home", "cctv", "camera", "doorbell", "lightbulb",
	"lightbulb-group", "lamp", "thermostat", "thermometer", "radiator", "air-conditioner",
	"fan", "water", "flash", "lightning-bolt", "solar-power", "battery-charging",
	"ev-station", "car", "flower", "sprinkler", "tree", "weather-partly-cloudy",
	"calendar", "chart-line", "gauge", "speaker", "television", "music", "robot-vacuum",
	"server", "router-wireless", "cat", "dog", "account-group", "bell",
}

var offered = sync.OnceValue(func() []setting.Option {
	out := make([]setting.Option, 0, len(icons))
	for _, name := range icons {
		if mdi.Named(name) == 0 {
			continue
		}
		label := strings.ReplaceAll(name, "-", " ")
		out = append(out, setting.Option{
			Value: "mdi:" + name,
			Label: strings.ToUpper(label[:1]) + label[1:],
		})
	}
	return out
})

// iconChoices adds a slot's icon set some other way, so the list can still show it.
func iconChoices(slot int) func() []setting.Option {
	return func() []setting.Option {
		out := offered()
		have := config.Get().Dashboards.Slot(slot).Icon
		if have == "" ||
			slices.ContainsFunc(out, func(o setting.Option) bool { return o.Value == have }) {
			return out
		}
		return append(slices.Clip(out), setting.Option{Value: have, Label: have})
	}
}

func icon(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	for _, o := range offered() {
		if strings.EqualFold(o.Value, v) || strings.EqualFold(o.Label, v) {
			return o.Value, nil
		}
	}
	name := strings.TrimPrefix(strings.ToLower(v), "mdi:")
	if mdi.Named(name) == 0 {
		return "", fmt.Errorf("the display has no icon %q", v)
	}
	return "mdi:" + name, nil
}

func group(slot int) setting.Group { return setting.Group("Custom " + strconv.Itoa(slot+1)) }

func name(slot int, field string) string {
	return "custom" + strconv.Itoa(slot+1) + "_" + field
}

// The shared catalog has no words for LANovo's slots.
func words() string {
	var b strings.Builder
	b.WriteString("lovelace:\n  group:\n    customdashboards: Custom dashboards\n")
	for slot := range config.DashboardSlots {
		fmt.Fprintf(&b, "    custom%d: Custom dashboard %d\n", slot+1, slot+1)
	}
	b.WriteString("  option:\n")
	for slot := range config.DashboardSlots {
		fmt.Fprintf(&b, "    %s:\n      none: None\n", name(slot, "dashboard"))
		fmt.Fprintf(&b, "    %s:\n      first: First view\n", name(slot, "view"))
		fmt.Fprintf(&b, "    %s:\n      default: Default\n", name(slot, "icon"))
	}
	b.WriteString("  setting:\n")
	fmt.Fprintf(&b, "    %s:\n      _: %q\n      help: %q\n", restart, "Restart to apply",
		"Custom dashboards become apps when LANovo starts. After turning a slot on or off, "+
			"or changing an app ID or icon, restart before using it. Switching this on restarts LANovo now")
	for slot := range config.DashboardSlots {
		for _, w := range []struct{ field, title, help string }{
			{"name", "Name", "Name of the app in Apps and the dock"},
			{"dashboard", "Dashboard", "Home Assistant dashboard the app opens; None removes the app after a restart"},
			{"view", "View", "View of the dashboard to open; empty opens its first view"},
			{"app", "App ID", fmt.Sprintf(
				"ID for the open app action, lowercase letters, digits, - and _; empty uses %s",
				config.SlotID(slot))},
			{"icon", "Icon", "Icon in Apps and the dock; Default uses " + config.DefaultDashboardIcon},
		} {
			fmt.Fprintf(
				&b,
				"    %s:\n      _: %q\n      help: %q\n",
				name(slot, w.field),
				w.title,
				w.help,
			)
		}
	}
	return b.String()
}

func init() {
	if err := say.Load("en", words()); err != nil {
		panic(err)
	}
}

var id = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

var builtin = []string{
	schema.AppPlayer, schema.AppCalls, schema.AppMirror, schema.AppShopping,
	schema.AppCalendar, schema.AppRadio, schema.AppMusic, schema.AppRadar,
	schema.AppAlarms, schema.AppCameras, schema.AppLights, schema.AppSwitches,
	schema.AppDoorbell, schema.AppPhotos, schema.AppPlex, schema.AppJellyfin,
	schema.AppTwitch, schema.AppRecipes, schema.AppThermostat, schema.AppTimers,
	schema.AppHomeAlarm, schema.AppTV, schema.AppYouTube,
}

// edit changes one slot of a fresh copy of the list, so the saved list is never written in place.
func edit(c *config.Dashboards, slot int, change func(*config.CustomDashboard)) {
	list := slices.Clone(c.List)
	for len(list) <= slot {
		list = append(list, config.CustomDashboard{})
	}
	change(&list[slot])
	c.List = list
}

func text(
	slot int,
	field, icon string,
	most int,
	at func(*config.CustomDashboard) *string,
) Setting {
	return Setting{
		Name:     name(slot, field),
		Kind:     setting.Text,
		Group:    group(slot),
		Icon:     icon,
		NoEntity: true,
		Read:     func(c *config.Dashboards) string { d := c.Slot(slot); return *at(&d) },
		Write: func(c *config.Dashboards, v string) error {
			r := []rune(strings.TrimSpace(v))
			if most > 0 && len(r) > most {
				r = r[:most]
			}
			edit(c, slot, func(d *config.CustomDashboard) { *at(d) = string(r) })
			return nil
		},
	}
}

func rows(slot int) []Setting {
	return []Setting{
		text(slot, "name", "mdi:rename", nameMost,
			func(d *config.CustomDashboard) *string { return &d.Name }),
		{
			Name:     name(slot, "dashboard"),
			Kind:     setting.Choice,
			Group:    group(slot),
			Icon:     "mdi:view-dashboard",
			NoEntity: true,
			Options:  []setting.Option{{Value: "", Key: "none"}},
			More:     known.dashboards,
			Read:     func(c *config.Dashboards) string { return c.Slot(slot).Dashboard },
			Write: func(c *config.Dashboards, v string) error {
				v = strings.Trim(strings.TrimSpace(v), "/")
				edit(c, slot, func(d *config.CustomDashboard) {
					if d.Dashboard != v {
						d.View = ""
					}
					d.Dashboard = v
				})
				return nil
			},
		},
		{
			Name:     name(slot, "view"),
			Kind:     setting.Choice,
			Group:    group(slot),
			Icon:     "mdi:view-carousel",
			NoEntity: true,
			Options:  []setting.Option{{Value: "", Key: "first"}},
			More: func() []setting.Option {
				return known.views(config.Get().Dashboards.Slot(slot).Dashboard)
			},
			Read: func(c *config.Dashboards) string { return c.Slot(slot).View },
			Write: func(c *config.Dashboards, v string) error {
				v = strings.Trim(strings.TrimSpace(v), "/")
				edit(c, slot, func(d *config.CustomDashboard) { d.View = v })
				return nil
			},
		},
		{
			Name:     name(slot, "app"),
			Kind:     setting.Text,
			Group:    group(slot),
			Icon:     "mdi:identifier",
			NoEntity: true,
			Read:     func(c *config.Dashboards) string { return c.Slot(slot).ID },
			Write: func(c *config.Dashboards, v string) error {
				v = strings.TrimSpace(v)
				if err := usable(c, slot, v); err != nil {
					return err
				}
				edit(c, slot, func(d *config.CustomDashboard) { d.ID = v })
				return nil
			},
		},
		{
			Name:     name(slot, "icon"),
			Kind:     setting.Choice,
			Group:    group(slot),
			Icon:     "mdi:emoticon-outline",
			NoEntity: true,
			Options:  []setting.Option{{Value: "", Key: "default"}},
			More:     iconChoices(slot),
			Read:     func(c *config.Dashboards) string { return c.Slot(slot).Icon },
			Write: func(c *config.Dashboards, v string) error {
				v, err := icon(v)
				if err != nil {
					return err
				}
				edit(c, slot, func(d *config.CustomDashboard) { d.Icon = v })
				return nil
			},
		},
	}
}

func usable(c *config.Dashboards, slot int, v string) error {
	if v == "" {
		return nil
	}
	if !id.MatchString(v) {
		return fmt.Errorf("app ID %q needs lowercase letters, digits, - or _", v)
	}
	if slices.Contains(builtin, v) {
		return fmt.Errorf("app ID %q is a built-in app", v)
	}
	for other := range config.DashboardSlots {
		if other != slot && c.AppID(other) == v {
			return fmt.Errorf("app ID %q is custom dashboard %d's", v, other+1)
		}
	}
	return nil
}

var Table = sync.OnceValue(func() *setting.Table[config.Dashboards] {
	all := []Setting{{
		Name:     restart,
		Kind:     setting.Toggle,
		Group:    restartGroup,
		Icon:     "mdi:restart",
		Local:    true,
		NoEntity: true,
		Read:     func(*config.Dashboards) string { return setting.OnOff(false) },
		Write: func(_ *config.Dashboards, v string) error {
			if _, ok := setting.Boolean(v); !ok {
				return fmt.Errorf("%s takes on or off, not %q", restart, v)
			}
			return nil
		},
	}}
	groups := []setting.Group{restartGroup}
	for slot := range config.DashboardSlots {
		all = append(all, rows(slot)...)
		groups = append(groups, group(slot))
	}
	return setting.NewTable(domain, groups, all,
		setting.Messages{Text: say.T, Missing: say.Missing})
})

var controls = sync.OnceValue(func() *setting.Controls[config.Dashboards] {
	return &setting.Controls[config.Dashboards]{
		Table: Table(),
		Read:  config.DashboardsSection.Read,
		Save: func(s Setting, v string) error {
			if s.Name == restart {
				if on, _ := setting.Boolean(v); on {
					update.Restart("custom dashboards changed")
				}
				return nil
			}
			return setting.Store(config.DashboardsSection, s, v)
		},
	}
})

// boards holds Home Assistant's dashboards, for the slots' choices.
type boards struct {
	mu   sync.Mutex
	list []homeassistant.Dashboard
}

var known boards

func (b *boards) refresh() {
	ctx, cancel := context.WithTimeout(context.Background(), listLimit)
	defer cancel()
	got, err := product.Get().Controller.Dashboards(ctx, layout.Slug(config.Get().Device.Name))
	if err != nil {
		slog.Debug("the dashboard list for custom dashboards could not be fetched", "err", err)
		return
	}
	b.mu.Lock()
	b.list = got.Dashboards
	b.mu.Unlock()
	controls().Refresh()
}

func (b *boards) dashboards() []setting.Option {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]setting.Option, 0, len(b.list))
	for _, d := range b.list {
		out = append(out, setting.Option{Value: d.Path, Label: d.Title})
	}
	return out
}

func (b *boards) views(dashboard string) []setting.Option {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, d := range b.list {
		if d.Path != dashboard {
			continue
		}
		out := make([]setting.Option, 0, len(d.Views))
		for _, v := range d.Views {
			out = append(out, setting.Option{Value: v.Path, Label: v.Title})
		}
		return out
	}
	return nil
}
