package main

import (
	"fmt"
)

type AttrType string

const (
	AttrNormal      AttrType = "normal"
	AttrTexCoord    AttrType = "texcoord0"
	AttrColor       AttrType = "color0"
	AttrTangent     AttrType = "tangent"
	AttrSkinIndices AttrType = "skinIndex"
	AttrSkinWeights AttrType = "skinWeight"
)

type Attr struct {
	Kind   AttrType
	Data   []float32
	Stride int
}

type Mesh struct {
	Vertices []float32
	Indices  []int32
	Attrs    map[AttrType]Attr
}

// Func to 
func new_mesh(vertices []float32, indices []int32, attrs ...Attr) (*Mesh, error) {
	if len(vertices)%3 != 0 {
		return nil, fmt.Errorf("Vertices must be multiple of 3, mesh could not be instantiated.")
	}
	mesh := &Mesh{
		Vertices: vertices,
		Indices:  indices,
		Attrs:    make(map[AttrType]Attr),
	}

	for _, attribute := range attrs {
		err := mesh.add_attribute(attribute)
		if err != nil {
			return nil, err
		}
	}

	return mesh, nil
}

// Function that adds an attribute to a mesh.
// Will return an error if the stride mismatches the underlying data.
func (m *Mesh) add_attribute(attr Attr) error {
	if len(attr.Data)%attr.Stride != 0 {
		return fmt.Errorf("Added attribute of kind: '%s', has stride mismatch.", attr.Kind)
	}
	m.Attrs[attr.Kind] = attr
	return nil
}
