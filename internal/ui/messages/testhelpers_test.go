package messages

import (
	"context"
	goimage "image"

	imgpkg "mtx/internal/image"
)

type fakePlaceFetcher struct {
	prerendered map[string]imgpkg.Render
	err         error
}

func newFakePlaceFetcher() *fakePlaceFetcher {
	return &fakePlaceFetcher{prerendered: map[string]imgpkg.Render{}}
}
func (f *fakePlaceFetcher) setPrerendered(key string, _ goimage.Point, r imgpkg.Render) {
	f.prerendered[key] = r
}
func (f *fakePlaceFetcher) Prerendered(key string, _ goimage.Point, _ imgpkg.Protocol) (imgpkg.Render, bool) {
	r, ok := f.prerendered[key]
	return r, ok
}
func (f *fakePlaceFetcher) Fetch(context.Context, imgpkg.FetchRequest) (imgpkg.FetchResult, error) {
	if f.err != nil {
		return imgpkg.FetchResult{}, f.err
	}
	return imgpkg.FetchResult{}, nil
}
func (f *fakePlaceFetcher) FetchResult(context.Context, imgpkg.FetchRequest) (imgpkg.FetchResult, error) {
	return f.Fetch(context.Background(), imgpkg.FetchRequest{})
}
func (f *fakePlaceFetcher) Cache() *imgpkg.Cache            { return nil }
func (f *fakePlaceFetcher) Prune() error                    { return nil }
func (f *fakePlaceFetcher) SetDownloader(imgpkg.Downloader) {}
func (f *fakePlaceFetcher) InvalidatePrerender()            {}
