package keys

type KeyMap map[Key]func()

func NewKeymap() KeyMap {
	return make(KeyMap)
}

func (km KeyMap) Put(key Key, cb func()) KeyMap {
	km[key] = cb
	return km
}

func (km KeyMap) Contains(key Key) bool {
	_, found := km[key]
	return found
}

func (km KeyMap) Remove(key Key) KeyMap {
	delete(km, key)
	return km
}

func (km KeyMap) Get(key Key) func() {
	return km[key]
}

func (km KeyMap) Invoke(key Key) (invoked bool) {
	if km == nil {
		return false
	}

	cb, found := km[key]
	if !found {
		return false
	}

	cb()
	return true
}

func (km KeyMap) PutFrom(other KeyMap) KeyMap {
	for key, cb := range other {
		km[key] = cb
	}
	return km
}

func (km KeyMap) ReplaceWith(other KeyMap) KeyMap {
	return km.Clear().PutFrom(other)
}

func (km KeyMap) Clear() KeyMap {
	clear(km)
	return km
}
