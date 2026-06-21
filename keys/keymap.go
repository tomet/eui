package keys

type Keymap map[Key]func()

func NewKeymap() Keymap {
	return make(Keymap)
}

func (km Keymap) Put(key Key, cb func()) Keymap {
	km[key] = cb
	return km
}

func (km Keymap) Contains(key Key) bool {
	_, found := km[key]
	return found
}

func (km Keymap) Remove(key Key) Keymap {
	delete(km, key)
	return km
}

func (km Keymap) Get(key Key) func() {
	return km[key]
}

func (km Keymap) Invoke(key Key) (invoked bool) {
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

func (km Keymap) PutFrom(other Keymap) Keymap {
	for key, cb := range other {
		km[key] = cb
	}
	return km
}

func (km Keymap) ReplaceWith(other Keymap) Keymap {
	return km.Clear().PutFrom(other)
}

func (km Keymap) Clear() Keymap {
	clear(km)
	return km
}
