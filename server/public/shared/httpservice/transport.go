// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package httpservice

import (
	"net/http"
	"net/url"
	"strings"
)

// xUserAgentSuffix is appended to the default user agent for requests to X. X only includes OpenGraph tags in the page
// when the user agent contains the name of a link preview crawler it knows, and Mattermost-Bot isn't one of them. Which
// name is used matters: with Discordbot the tags include the text of the post, with facebookexternalhit they don't.
const xUserAgentSuffix = " (like Discordbot/2.0)"

// MattermostTransport is an implementation of http.RoundTripper that ensures each request contains a custom user agent
// string to indicate that the request is coming from a Mattermost instance.
type MattermostTransport struct {
	// Transport is the underlying http.RoundTripper that is actually used to make the request
	Transport http.RoundTripper
}

func (t *MattermostTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", userAgentForURL(req.URL))

	return t.Transport.RoundTrip(req)
}

func userAgentForURL(u *url.URL) string {
	if u == nil {
		return defaultUserAgent
	}

	switch strings.ToLower(u.Hostname()) {
	case "x.com", "www.x.com", "mobile.x.com", "twitter.com", "www.twitter.com", "mobile.twitter.com":
		return defaultUserAgent + xUserAgentSuffix
	default:
		return defaultUserAgent
	}
}
