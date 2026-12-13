package config

import "strconv"

// Dashboards are Home Assistant dashboards opened as apps, one per slot.
type Dashboards struct {
	List []CustomDashboard `json:"list"`
}

type CustomDashboard struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	Icon      string `json:"icon,omitempty"`
	Dashboard string `json:"dashboard"`
	View      string `json:"view,omitempty"`
}

const (
	DashboardSlots       = 6
	DefaultDashboardIcon = "mdi:view-dashboard-variant"
)

// SlotID is the app ID a slot gets when none is set.
func SlotID(slot int) string { return "dashboard" + strconv.Itoa(slot+1) }

func (d CustomDashboard) Glyph() string {
	if d.Icon == "" {
		return DefaultDashboardIcon
	}
	return d.Icon
}

func (d CustomDashboard) Path() string {
	if d.View == "" {
		return d.Dashboard
	}
	return d.Dashboard + "/" + d.View
}

// Slot is a copy of one slot, empty past the end of the list.
func (d Dashboards) Slot(slot int) CustomDashboard {
	if slot < len(d.List) {
		return d.List[slot]
	}
	return CustomDashboard{}
}

// AppID is the slot's own ID, or its slot ID.
func (d Dashboards) AppID(slot int) string {
	if id := d.Slot(slot).ID; id != "" {
		return id
	}
	return SlotID(slot)
}

// Entries are the slots with a dashboard, each with its app ID and a name.
func (d Dashboards) Entries() []CustomDashboard {
	var out []CustomDashboard
	for slot := range min(len(d.List), DashboardSlots) {
		c := d.List[slot]
		if c.Dashboard == "" {
			continue
		}
		c.ID = d.AppID(slot)
		if c.Name == "" {
			c.Name = c.Dashboard
		}
		out = append(out, c)
	}
	return out
}

func (d Dashboards) Find(id string) (CustomDashboard, bool) {
	for _, c := range d.Entries() {
		if c.ID == id {
			return c, true
		}
	}
	return CustomDashboard{}, false
}
