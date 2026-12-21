package util

import (
	"errors"
	"iter"
)

// Name provides a generated name which will be unique within the scope of a type.
//
// Note that a Name is lazily created, so until the first time String() is called, IsUsed() will return false.
// This allows for code for a Name() to be generated only if the Name has been used already.
type Name interface {
	// String returns the generated name.
	String() string

	// IsReferenced returns true if the Name has been referenced somewhere
	IsReferenced() bool
}

// NameFactory defines a factory of a Name's value.
type NameFactory func() string

func (factory NameFactory) Create() Name {
	return &name{factory: factory}
}

func NewName(factory NameFactory) Name {
	return factory.Create()
}

type name struct {
	factory NameFactory // factory method for this type
	name    string      // name, "" if not yet initialised
}

func (v *name) String() string {
	if v.name == "" {
		v.name = v.factory()
	}
	return v.name
}

func (v *name) IsReferenced() bool {
	return v.name != ""
}

// StringName returns a Name using a fixed string rather than a factory.
// The Name returned is still Lazy in that the name only gets initialized upon first use.
// This will panic if "" is passed to it.
func StringName(name string) Name {
	if name == "" {
		panic("StringName cannot be \"\"")
	}
	return NewName(func() string {
		return name
	})
}

// FixedName returns a Name which has a fixed value.
// Unlike NewName() or StringName(), the Name returned is not lazy, so the value generated using the Name is always generated.
// This will panic if "" is passed to it.
func FixedName(s string) Name {
	if s == "" {
		panic("FixedName cannot be \"\"")
	}
	return &name{name: s}
}

type NameSet interface {
	// Add a Name and a NameHandler to the set
	Add(Name, NameWriter)

	// ReferencedNames returns an iterator of Names which have been referenced
	ReferencedNames() iter.Seq[Name]

	// ReferencedHandlers returns an iterator of BlockWriter's where the associated Name has been referenced
	ReferencedHandlers() iter.Seq2[Name, NameWriter]

	// HasReferences returns true if any name in the set is referenced
	HasReferences() bool
}

type NameWriter func(n Name, w Writer)

func NewNameSet() NameSet {
	return &nameSet{m: make(map[Name]NameWriter)}
}

type nameSet struct {
	m map[Name]NameWriter // Map of Name to NameHandler
	l []Name              // List of Name in order added, e.g. created
}

func (s *nameSet) Add(n Name, h NameWriter) {
	// Append only if we don't have it
	if _, exists := s.m[n]; exists {
		panic(errors.New("somehow calling Add twice for same name"))
	}
	s.m[n] = h
	s.l = append(s.l, n)
}

func (s *nameSet) HasReferences() bool {
	for _, n := range s.l {
		if n.IsReferenced() {
			return true
		}
	}
	return false
}

func (s *nameSet) ReferencedNames() iter.Seq[Name] {
	return func(yield func(Name) bool) {
		for _, n := range s.l {
			if n.IsReferenced() && !yield(n) {
				return
			}
		}
	}
}

func (s *nameSet) ReferencedHandlers() iter.Seq2[Name, NameWriter] {
	return func(yield func(Name, NameWriter) bool) {
		// Use ReferencedNames() so we iterate in the order they were added and not that of the map
		for n := range s.ReferencedNames() {
			if h := s.m[n]; h != nil && !yield(n, h) {
				return
			}
		}
	}
}
