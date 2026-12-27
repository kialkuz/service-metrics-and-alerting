package model

import "testing"

type mockResetter struct {
	value string
}

func (m *mockResetter) Reset() {
	m.value = ""
}

func TestPoolWithNilFactory(t *testing.T) {
	p := New[*mockResetter](nil)

	got := p.Get()

	if got != nil {
		t.Errorf("expected zero value (nil), got %v", got)
	}
}

func TestPoolWithFactory(t *testing.T) {
	p := New[*mockResetter](func() *mockResetter {
		return &mockResetter{value: "created"}
	})

	// Проверяем создание объекта фабрикой.
	obj := p.Get()

	if obj == nil {
		t.Fatal("expected object, got nil")
	}

	if obj.value != "created" {
		t.Errorf("expected value 'created', got %q", obj.value)
	}

	// Проверяем сброс объекта и возврат в пул.
	obj.value = "some data"
	p.Put(obj)

	obj = p.Get()

	if obj == nil {
		t.Fatal("expected object, got nil")
	}

	if obj.value != "some data" {
		t.Errorf("expected value 'some data', got %q", obj.value)
	}
}
