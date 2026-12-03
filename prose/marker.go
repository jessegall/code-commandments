package prose

import (
	"regexp"
	"strings"
)

var marker = regexp.MustCompile(`^(?:@(?:(?:sin|fixed|righteous)\s+\w+|example\s+\w+\s+(?:bad|good))|JesseGall\\CodeCommandments\\Testing\\(?:Sinful|Fixed|Righteous))$`)

func IsFixtureMarker(words string) bool {
	return marker.MatchString(strings.TrimSpace(words))
}
