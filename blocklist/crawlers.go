package blocklist

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"regexp/syntax"
	"strings"
)

// crawlers are the User-Agent patterns of known bots. Most patterns are plain
// text, which is searched for as it is; the rest are regular expressions.
type crawlers struct {
	texts   []string
	regexps []*regexp.Regexp
}

func (c crawlers) match(ua string) bool {
	for _, text := range c.texts {
		if strings.Contains(ua, text) {
			return true
		}
	}
	for _, re := range c.regexps {
		if re.MatchString(ua) {
			return true
		}
	}
	return false
}

// minCrawlers is the fewest patterns the list must have; it has over 700, so
// less is a broken download.
const minCrawlers = 100

// parseCrawlers reads crawler-user-agents.json: an array of objects with a
// "pattern", and much more that isn't used. It's decoded one object at a time,
// as the file is half a megabyte of example User-Agents.
func parseCrawlers(r io.Reader) (crawlers, error) {
	var c crawlers
	dec := json.NewDecoder(r)
	if t, err := dec.Token(); err != nil || t != json.Delim('[') {
		return crawlers{}, fmt.Errorf("not a JSON array: %v", err)
	}
	for dec.More() {
		var entry struct {
			Pattern string `json:"pattern"`
		}
		if err := dec.Decode(&entry); err != nil {
			return crawlers{}, err
		}
		// The patterns are written for PCRE. The few that Go can't compile
		// are skipped rather than losing the list over them.
		parsed, err := syntax.Parse(entry.Pattern, syntax.Perl)
		if err != nil || entry.Pattern == "" {
			continue
		}
		if parsed.Op == syntax.OpLiteral && parsed.Flags&syntax.FoldCase == 0 {
			c.texts = append(c.texts, string(parsed.Rune))
		} else if re, err := regexp.Compile(entry.Pattern); err == nil {
			c.regexps = append(c.regexps, re)
		}
	}
	if _, err := dec.Token(); err != nil { // The closing bracket.
		return crawlers{}, err
	}
	if n := len(c.texts) + len(c.regexps); n < minCrawlers {
		return crawlers{}, fmt.Errorf("only %d patterns; expected at least %d", n, minCrawlers)
	}
	return c, nil
}
