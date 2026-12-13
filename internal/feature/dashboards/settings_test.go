package dashboards

import (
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

func TestRestartIsOnlyASwitch(t *testing.T) {
	s, ok := Table().Find(restart)
	if !ok {
		t.Fatal("no restart row")
	}
	if s.Portable() {
		t.Error("the restart switch would be exported and synced")
	}
	var c config.Dashboards
	if err := s.Write(&c, "on"); err != nil {
		t.Error(err)
	}
	if err := s.Write(&c, "maybe"); err == nil {
		t.Error("the restart switch took maybe")
	}
	if fields := controls().Fields(); fields[0].Name != restart {
		t.Errorf("the first row is %s, want the restart note", fields[0].Name)
	}
}
