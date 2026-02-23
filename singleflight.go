package syncutil

import xsingleflight "golang.org/x/sync/singleflight"

type Singleflight[K ~string, V any] struct {
	group xsingleflight.Group
}

func (s *Singleflight[K, V]) Do(key K, fn func() (V, error)) (value V, err error) {
	loaded, err, _ := s.group.Do(string(key), func() (any, error) {
		return fn()
	})
	var v V
	if typedV, ok := loaded.(V); ok {
		v = typedV
	}
	return v, err
}
