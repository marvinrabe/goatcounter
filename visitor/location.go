package visitor

import "strings"

// country gets the ISO 3166-1 alpha-2 code from the CDN's country header, or
// "" if it isn't a country we know about.
func country(header string) string {
	if c := strings.ToUpper(strings.TrimSpace(header)); countryNames[c] != "" {
		return c
	}
	return ""
}

// CountryName gets the English name for a country code, or "" if it's
// unknown.
func CountryName(code string) string { return countryNames[code] }
