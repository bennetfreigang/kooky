package zen

import (
	"github.com/browserutils/kooky"
	"github.com/browserutils/kooky/internal/firefox"
	"github.com/browserutils/kooky/internal/firefox/find"
)

type zenFinder struct{}

var _ kooky.CookieStoreFinder = (*zenFinder)(nil)

func init() {
	kooky.RegisterFinder("zen", &zenFinder{})
}

func (f *zenFinder) FindCookieStores() kooky.CookieStoreSeq {
	return firefox.CookieStoresForProfiles(
		find.FindProfiles(zenRoots, "zen"),
	)
}
