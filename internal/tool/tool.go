package tool

import "strings"

func GetRoutKet(Types ...string) string {
	if len(Types) == 0 {
		return ""
	}
	if len(Types) <= 3 {
		return strings.Join(Types, " ")
	} else {
		return strings.Join(Types[:3], " ")
	}
} // pass onebot11 protocol three-level type, can omit if less than three levels
