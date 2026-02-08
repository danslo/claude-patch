package main

import (
	"bytes"

	"claude-patch/patches"
)

type siteStatus int

const (
	statusCanApply siteStatus = iota
	statusApplied
	statusUnknown
)

func checkSite(data []byte, site patches.PatchSite) siteStatus {
	end := site.Offset + len(site.Search)
	if end > len(data) {
		return statusUnknown
	}
	actual := data[site.Offset:end]
	if bytes.Equal(actual, site.Replace) {
		return statusApplied
	}
	if bytes.Equal(actual, site.Search) {
		return statusCanApply
	}
	return statusUnknown
}

func applySite(data []byte, site patches.PatchSite) {
	copy(data[site.Offset:], site.Replace)
}
