package model

type Resetter interface {
	Reset()
}

type Pool[T []Resetter] struct {
	objects []T
}

func New[T []Resetter](li []Resetter) *Pool[T] {
	var p Pool[T]

	return &p
}

func (p *Pool[T]) Get(i int) T {
	if i < len(p.objects) {
		return p.objects[i]
	}

	var empty T

	return empty
}

func (p *Pool[T]) Put(o T) int {
	p.objects = append(p.objects, o)

	return len(p.objects) - 1
}
