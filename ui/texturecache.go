package ui

import (
	"container/list"
	"sync/atomic"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/tomet/must"
)

const (
	textureCacheSize uint64 = 1024 * 1024 * 256 // 256 MB
)

type textureCache struct {
	entriesMap  map[imageId]*list.Element
	entriesList *list.List

	nextImageId atomic.Uint64

	freeSize  uint64
	cacheSize uint64
}

type cacheEntry struct {
	id      imageId
	size    uint64
	texture *sdl.Texture
}

type imageId uint64

var (
	texturesCache = &textureCache{
		entriesMap:  map[imageId]*list.Element{},
		entriesList: list.New(),
		cacheSize:   textureCacheSize,
		freeSize:    textureCacheSize,
	}
)

func (tc *textureCache) getNewImageId() imageId {
	return imageId(tc.nextImageId.Add(1))
}

// Muß unbedingt im Render-Thread aufgerufen werden (also während [Widget.Draw]), da
// sdl.Texture.Destroy() immer nur im Render-Thread erlaubt ist!
func (tc *textureCache) withTextureForImage(img *Image, render func(*sdl.Texture)) {
	if elem, found := tc.entriesMap[img.id]; found {
		tc.entriesList.MoveToFront(elem)
		entry := elem.Value.(*cacheEntry)
		render(entry.texture)
		return
	}

	size := img.ByteSize()

	if size > tc.cacheSize {
		// das Image passt sowieso nicht in den Cache -> NICHT cachen!
		texture := tc.createTexture(img)
		defer texture.Destroy()
		render(texture)
		return
	}

	// ggf. Speicher für das neue Bild freigeben
	retry := 0
	for size > tc.freeSize {
		tc.destroyOldestEntry()
		retry++
		if retry > 100000 {
			// Irgendwann muss mal genug Speicher frei sein!
			// Oben wurde bereits geprüft, ob das Bild
			// in den Cache passt!
			must.NotReach()
		}
	}

	entry := &cacheEntry{
		id:      img.id,
		size:    size,
		texture: tc.createTexture(img),
	}

	elem := tc.entriesList.PushFront(entry)
	tc.entriesMap[img.id] = elem

	render(entry.texture)
}

func (tc *textureCache) destroyOldestEntry() {
	if elem := tc.entriesList.Back(); elem != nil {
		entry := elem.Value.(*cacheEntry)
		entry.texture.Destroy()
		tc.entriesList.Remove(elem)
		delete(tc.entriesMap, entry.id)
		tc.freeSize += entry.size
		return
	}
	// darf nie erreicht werden, da zuvor schon geprüft wurde,
	// ob das neue Image in den Cache passt!
	must.NotReach()
}

func (tc *textureCache) createTexture(img *Image) *sdl.Texture {
	w, h := img.WidthAndHeight()

	texture := must.Succeed2(App.renderer.CreateTexture(
		sdl.PIXELFORMAT_RGBA32,
		sdl.TEXTUREACCESS_STATIC,
		w, h,
	))

	must.Succeed(texture.Update(nil, img.rgba.Pix, int32(img.rgba.Stride)))

	texture.SetBlendMode(sdl.BLENDMODE_BLEND)

	return texture
}

func (tc *textureCache) clear() {
	for elem := tc.entriesList.Front(); elem != nil; elem = elem.Next() {
		entry := elem.Value.(*cacheEntry)
		entry.texture.Destroy()
	}

	// Init() leert die Liste!
	tc.entriesList.Init()
	clear(tc.entriesMap)
	tc.freeSize = tc.cacheSize
}
