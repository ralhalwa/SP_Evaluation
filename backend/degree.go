package main

import (
	"regexp"
	"strings"
)

var yearPattern = regexp.MustCompile(`\b(?:(first|second|third|fourth|fifth|sixth|1st|2nd|3rd|[456]th)[ -]+(?:year|yr)|(?:year|yr)[ :#-]+([1-6]|one|two|three|four|five|six))\b`)

func degreeYear(s string) *int {
	s = strings.ToLower(s)
	if strings.Contains(s, "high school") || strings.Contains(s, "next year") || strings.Contains(s, "not yet") {
		return nil
	}
	matches := yearPattern.FindAllStringSubmatch(s, -1)
	if len(matches) != 1 {
		return nil
	}
	word := matches[0][1] + matches[0][2]
	for i, line := range []string{"first 1st one 1", "second 2nd two 2", "third 3rd three 3", "fourth 4th four 4", "fifth 5th five 5", "sixth 6th six 6"} {
		if strings.Contains(" "+line+" ", " "+word+" ") {
			v := i + 1
			return &v
		}
	}
	return nil
}

// Estimate at Piscine start. Four represents 4+.
func (cfg Rules) automaticYear(p Row) (*int, bool) {
	if y := degreeYear(str(p["degree"])); y != nil {
		return y, false
	}
	age, ok := p["age"].(int)
	if !ok || age < cfg.Entry {
		return nil, false
	}
	year := min(age-cfg.Entry+1, 4)
	return &year, true
}
