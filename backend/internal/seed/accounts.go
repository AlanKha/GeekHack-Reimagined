package seed

import (
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// categories are in display order.
var categories = []category{
	{"keyboards", "Keyboards", "Builds, reviews and the board you swear is the last one."},
	{"switches", "Switches", "Springs, stems, lube and long arguments about tactility."},
	{"keycaps", "Keycaps", "Profiles, plastics, legends and artisans."},
	{"making-stuff", "Making Stuff Together", "PCBs, firmware, cases and anything with a soldering iron nearby."},
	{"interest-checks", "Interest Checks", "Show an idea early and find out who would actually buy it."},
	{"group-buys", "Group Buys", "Running orders, production updates and shipping waves."},
	{"classifieds", "Classifieds", "Buy, sell and trade between members. Post timestamps."},
	{"off-topic", "Off Topic", "Everything that is not a keyboard, plus some things that nearly are."},
}

// demoAccounts are the two public logins. They exist in both scales.
func demoAccounts(joined time.Time) []user {
	return []user{
		{username: "demo", email: "demo@example.com", role: models.RoleUser, joined: joined,
			signature: "Shared demo account. Say hi, break nothing."},
		{username: "switchmod", email: "mod@example.com", role: models.RoleModerator, joined: joined,
			signature: "Mod. Timestamps are not optional."},
	}
}
