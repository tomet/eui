package keys

var (
	// Diese Funktion wird von [Chain] aufgerufen um eine
	// SubKeyMap zu aktivieren.
	//
	// Per Default wird ChainFunc vom ui-Package auf eine entsprechende,
	// anonyme Funktion gesetzt.
	ChainFunc func(km KeyMap)
)

// Liefert eine Funktion, welche eine Sub-KeyMap aktiviert. Also z.B.
// bei einem Editor eine Alt-M Submap.
//
//   km := keys.Keymap{
//       key.M.WithAlt(): keys.Chain(keys.KeyMap{
//           key.A: cmd.JumpToBOL,
//           key.E: cmd.JumpToEOL,
//       }),
//   }
func Chain(km KeyMap) func() {
	return func() {
		ChainFunc(km)
	}
}
