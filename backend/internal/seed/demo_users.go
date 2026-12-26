package seed

import (
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// demoUsers are invented. Any resemblance to a real forum account is accidental.
func demoUsers(now time.Time) []user {
	list := []struct {
		name      string
		joined    int // days ago
		signature string
	}{
		{"beigebox91", 720, "F122 / F77 / a closet I am not allowed to talk about"},
		{"solderwick", 715, "It's never the switch. It's the diode."},
		{"isoholdout", 702, "Big enter or no enter."},
		{"brasswort", 690, "60% brass by weight"},
		{"quietrow", 668, ""},
		{"stemwobble", 655, "measuring things nobody asked about"},
		{"oringo", 640, "**WTB:** more hours in the day"},
		{"thumbcluster", 611, "42 keys is plenty"},
		{"dyesubdiary", 590, "PBT or go home"},
		{"pcb_goblin", 577, "rev C fixes it"},
		{"halfplate", 540, ""},
		{"nylonfoam", 512, "tape mod apologist"},
		{"mothballmodel", 498, "Rescuing terminals since before it was a hobby"},
		{"leafbend", 460, "tactile, always tactile"},
		{"cableknit", 431, "coils by hand, slowly"},
		{"marzipanboard", 402, "pastel everything"},
		{"teakwood_tkl", 377, "sawdust in the hotswap sockets"},
		{"springswapper", 350, "62g is the correct answer"},
		{"numrowless", 322, ""},
		{"fjordcaps", 280, "blender renders and broken promises"},
		{"sunkenpath", 240, "HHKB layout, no arrows, no regrets"},
		{"lowprofilelou", 199, ""},
		{"ninetydegree", 262, "ortho is a lifestyle"},
		{"kaypad", 41, "first build in progress"},
		{"quarterinch", 6, ""},
	}
	users := make([]user, len(list))
	for i, u := range list {
		users[i] = user{username: u.name, email: u.name + "@example.com", role: models.RoleUser,
			signature: u.signature, joined: now.AddDate(0, 0, -u.joined)}
	}
	return users
}
