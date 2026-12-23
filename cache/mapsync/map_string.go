package mapsync

var (
	// sync map
	MapString *mapString
)

type mapString = syncMap[string]

func NewMapString() *mapString {
	return newSyncMap[string]()
}
