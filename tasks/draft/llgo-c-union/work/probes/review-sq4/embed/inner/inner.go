package inner

type T struct {
	X int32
	Y int32
}

type G[E any] struct {
	V E
	W int32
}
