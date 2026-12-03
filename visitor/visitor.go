// Package visitor tells what is stored about the visitor of a pageview, from
// its request. There is a file for every lookup:
//
//	request.go    FromRequest: what the request's headers tell, and the CDN's.
//	location.go   The country, from the CDN's header.
//	language.go   The language, from the Accept-Language.
//	useragent.go  ParseUserAgent: browser, OS, and device, from a User-Agent.
//	source.go     Source: source and referrer, from the referrer count.js sent.
//
// Data files are named after the lookup they're for: language_names.go, and
// so on. What isn't counted at all (bots, referrer spam, junk paths) is in
// blocklist.
package visitor
