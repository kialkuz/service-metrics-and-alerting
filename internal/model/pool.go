package model

import "sync"

type Resetter interface {
	Reset()
}

type Pool[T Resetter] struct {
	pool sync.Pool
}

func New[T Resetter](newFn func() T) *Pool[T] {
	return &Pool[T]{
		pool: sync.Pool{
			New: func() any {
				if newFn == nil {
					return nil
				}
				return newFn()
			},
		},
	}
}

func (p *Pool[T]) Get() T {
	obj := p.pool.Get()

	if obj == nil {
		var zero T
		return zero
	}

	return obj.(T)
}

func (p *Pool[T]) Put(o T) {
	buff := p.Get()

	// В конце отправляем буфер обратно в пул, чтобы переиспользовать
	defer p.pool.Put(o)

	// Сбрасываем буфер перед использованием, но выделенная память сохранится
	buff.Reset()
}
