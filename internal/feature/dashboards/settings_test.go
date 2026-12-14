package dashboards

import (
	"slices"
	"strings"
	"testing"

	"github.com/ygelfand/LANovo/internal/config"
)

func write(t *testing.T, c *config.Dashboards, setting, value string) error {
	t.Helper()
	s, ok := Table().Find(setting)
	if !ok {
		t.Fatalf("no setting %s", setting)
	}
	return s.Write(c, value)
}

func read(t *testing.T, c config.Dashboards, setting string) string {
	t.Helper()
	s, ok := Table().Find(setting)
	if !ok {
		t.Fatalf("no setting %s", setting)
	}
	return s.Read(&c)
}

func TestASlotBecomesAnApp(t *testing.T) {
	var c config.Dashboards
	for _, w := range [][2]string{
		{"custom3_name", " Energy "},
		{"custom3_dashboard", "/dashboard-energy/"},
		{"custom3_view", "today"},
	} {
		if err := write(t, &c, w[0], w[1]); err != nil {
			t.Fatal(err)
		}
	}
	entries := c.Entries()
	if len(entries) != 1 {
		t.Fatalf("entries = %+v, want one", entries)
	}
	e := entries[0]
	if e.ID != "dashboard3" || e.Name != "Energy" || e.Path() != "dashboard-energy/today" ||
		e.Glyph() != config.DefaultDashboardIcon {
		t.Errorf("entry = %+v, path %q", e, e.Path())
	}
	if got := read(t, c, "custom1_name"); got != "" {
		t.Errorf("an untouched slot reads %q", got)
	}
}

func TestAnotherDashboardForgetsTheView(t *testing.T) {
	c := config.Dashboards{List: []config.CustomDashboard{{Dashboard: "a", View: "v"}}}
	if err := write(t, &c, "custom1_dashboard", "b"); err != nil {
		t.Fatal(err)
	}
	if got := c.Slot(0); got.Dashboard != "b" || got.View != "" {
		t.Errorf("slot = %+v, want dashboard b and no view", got)
	}
}

func TestWritingLeavesTheSavedListAlone(t *testing.T) {
	saved := config.Dashboards{List: make([]config.CustomDashboard, 1, 4)}
	c := saved
	if err := write(t, &c, "custom1_name", "Kitchen"); err != nil {
		t.Fatal(err)
	}
	if saved.List[0].Name != "" {
		t.Errorf("the saved list changed: %+v", saved.List)
	}
}

func TestAppIDs(t *testing.T) {
	c := config.Dashboards{List: []config.CustomDashboard{{ID: "energy", Dashboard: "a"}}}
	for _, tc := range []struct{ value, says string }{
		{"Bad Id", "lowercase"},
		{"player", "built-in"},
		{"energy", "custom dashboard 1"},
		{"dashboard3", "custom dashboard 3"},
	} {
		err := write(t, &c, "custom2_app", tc.value)
		if err == nil || !strings.Contains(err.Error(), tc.says) {
			t.Errorf("app ID %q: %v, want an error saying %q", tc.value, err, tc.says)
		}
	}
	if err := write(t, &c, "custom2_app", "garden"); err != nil {
		t.Errorf("app ID garden: %v", err)
	}
	if err := write(t, &c, "custom2_app", ""); err != nil {
		t.Errorf("clearing the app ID: %v", err)
	}
}

func TestEverySlotHasWords(t *testing.T) {
	for _, f := range controls().Fields() {
		if strings.HasPrefix(f.Title, domain+".") || strings.HasPrefix(f.Group, domain+".") {
			t.Errorf("%s shows an identifier: title %q, group %q", f.Name, f.Title, f.Group)
		}
	}
}

func TestTheIconsAreInTheFont(t *testing.T) {
	if got := len(offered()); got != len(icons) {
		t.Errorf("the font draws %d of the %d offered icons", got, len(icons))
	}
}

func TestIcons(t *testing.T) {
	var c config.Dashboards
	for _, tc := range []struct{ value, want string }{
		{"mdi:flash", "mdi:flash"},
		{"Solar power", "mdi:solar-power"},
		{"MDI:Rocket", "mdi:rocket"},
		{"", ""},
	} {
		if err := write(t, &c, "custom1_icon", tc.value); err != nil {
			t.Errorf("icon %q: %v", tc.value, err)
			continue
		}
		if got := c.Slot(0).Icon; got != tc.want {
			t.Errorf("icon %q saved as %q, want %q", tc.value, got, tc.want)
		}
	}
	if err := write(t, &c, "custom1_icon", "mdi:no-such-icon-here"); err == nil {
		t.Error("an icon the font lacks was taken")
	}
}

func TestARestartIsNeededOnlyForWhatShowsAfterOne(t *testing.T) {
	saved := config.Dashboards{List: []config.CustomDashboard{
		{Name: "Energy", Dashboard: "energy"},
		{ID: "garden", Dashboard: "garden", Icon: "mdi:flower"},
	}}
	made := []*Dashboard{
		{slot: 0, id: "dashboard1", icon: config.DefaultDashboardIcon},
		{slot: 1, id: "garden", icon: "mdi:flower"},
	}
	if stale(made, saved) {
		t.Error("nothing changed, yet a restart is asked for")
	}
	edited := func(change func(*config.Dashboards)) config.Dashboards {
		c := config.Dashboards{List: slices.Clone(saved.List)}
		change(&c)
		return c
	}
	for what, now := range map[string]config.Dashboards{
		"a slot turned on":  edited(func(c *config.Dashboards) { c.List = append(c.List, config.CustomDashboard{Dashboard: "x"}) }),
		"a slot turned off": edited(func(c *config.Dashboards) { c.List[1].Dashboard = "" }),
		"a new app ID":      edited(func(c *config.Dashboards) { c.List[0].ID = "power" }),
		"a new icon":        edited(func(c *config.Dashboards) { c.List[1].Icon = "mdi:tree" }),
	} {
		if !stale(made, now) {
			t.Errorf("%s, yet no restart is asked for", what)
		}
	}
	for what, now := range map[string]config.Dashboards{
		"a new name":      edited(func(c *config.Dashboards) { c.List[0].Name = "Power" }),
		"a new dashboard": edited(func(c *config.Dashboards) { c.List[1].Dashboard = "yard" }),
		"a new view":      edited(func(c *config.Dashboards) { c.List[0].View = "today" }),
	} {
		if stale(made, now) {
			t.Errorf("%s shows when the app next opens, yet a restart is asked for", what)
		}
	}
}
