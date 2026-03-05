package nycps

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var meetingAtReg = regexp.MustCompile(`<a href="https://goo.gl[^<]+</a>`)

// MeetingLink returns a link to Google Maps from the given event description and location. Supply the target to name
// the link target.
func MeetingLink(desc, loc, target string) string {
	if loc == "" {
		return "TBD"
	}

	m := meetingAtReg.FindStringSubmatch(desc)
	if len(m) == 0 {
		locParts := strings.Split(loc, ",")
		if len(locParts) == 0 {
			return loc
		}
		return fmt.Sprintf(`<a target="%s" href="https://www.google.com/maps/search/?api=1&query=%s">%s</a>`, target, url.QueryEscape(loc), locParts[0])
	}

	meetingLink := m[0]
	meetingLink = strings.Replace(meetingLink, "<a href", `<a target="`+target+`" href`, 1)
	return meetingLink
}

func MeetingLoc(desc, loc string) string {
	if loc == "" {
		return "TBD"
	}

	m := meetingAtReg.FindStringSubmatch(desc)
	b := GetBorough(loc)
	//fmt.Printf("Borough: %s\n", b)
	if len(m) == 0 {
		locParts := strings.Split(loc, ",")
		if len(locParts) == 0 {
			return loc
		}
		return fmt.Sprintf(`<a target="psmap" href="https://www.google.com/maps/search/?api=1&query=%s">%s</a> in %s.`, url.QueryEscape(loc), locParts[0], b)
	}

	meetingLink := m[0]
	meetingLink = strings.Replace(meetingLink, "<a href", `<a target="psmap" href`, 1)

	return fmt.Sprintf("%s in %s.", meetingLink, b)
}

func GetBorough(loc string) string {
	parts := strings.Split(loc, ", ")
	fmt.Println(strings.Join(parts[:len(parts)-1], "|"))
	b := parts[len(parts)-3]
	if parts[len(parts)-2] != "NY" {
		return b
	}
	if b == "New York" {
		return "Manhattan"
	}
	if b != "Brooklyn" &&
		b != "Queens" &&
		b != "Bronx" {
		return "Queens"
	}
	return b
}
