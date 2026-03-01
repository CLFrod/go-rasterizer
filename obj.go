package main

import (
	"bufio"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	MAX_GROUPS = 100
)

// File used to decode obj files
// --------------------------------------------------
// | 			OBJ NOTES & SYMBOLS					|
// --------------------------------------------------
//  v: vertex, followed by 3 floats
// 	vn: normals, followed by 3 floats
// 	vt: texture coords, followed by 2 floats
//  f: face definition, listed as groups of vertices, with 1-indexed vertices i.e 1-8 not 0-7.
//  g: defines groups, can be a singular face as a group, or defining multiple objects. Effectively acts as a hierarchy.
//  Vertices are the only required values,
//  Ignore #'s
// Notes:
// A face definition can reference any vertex as long as the vertex is listed before the face definition.

// A function to read an obj file
// Currently ignores groups
func read_obj(filepath string) (*Mesh, error) {
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
		return &Mesh{}, err
	}
	var reader *bufio.Reader = bufio.NewReader(file)
	var positions []float32
	var indices []int32

	// TODO: Handle normals and tex_coords provided by the obj file.
	//var normals []float32
	//var tex_coords []float32
	for {
		bytes, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		split_line := strings.Split(string(bytes), " ")
		if bytes[0] == 'v' {
			// clean up:
			vs1 := strings.TrimSpace(split_line[1])
			vs2 := strings.TrimSpace(split_line[2])
			vs3 := strings.TrimSpace(split_line[3])

			v1, err := strconv.ParseFloat(vs1, 32)
			if err != nil {
				return nil, err
			}
			v2, err := strconv.ParseFloat(vs2, 32)
			if err != nil {
				return nil, err
			}
			v3, err := strconv.ParseFloat(vs3, 32)
			if err != nil {
				return nil, err
			}
			positions = append(positions, float32(v1), float32(v2), float32(v3))
		}
		// eventually consider the format where you can have 1/1/1 2/2/2 3/3/3 for each face mapped to vertex_index/tex_coord_index/normal_index
		if bytes[0] == 'f' {
			// clean up:
			fs1 := strings.TrimSpace(split_line[1])
			fs2 := strings.TrimSpace(split_line[2])
			fs3 := strings.TrimSpace(split_line[3])

			f1, err := strconv.ParseInt(fs1, 10, 32)
			if err != nil {
				return nil, err
			}
			f2, err := strconv.ParseInt(fs2, 10, 32)
			if err != nil {
				return nil, err
			}
			f3, err := strconv.ParseInt(fs3, 10, 32)
			if err != nil {
				return nil, err
			}
			indices = append(indices, int32(f1)-1, int32(f2)-1, int32(f3)-1)
		}
		//if string(bytes[0:1]) == "vn" {
		//	vn1, err := strconv.ParseFloat(string(split_line[1]), 32)
		//	if err != nil {
		//		return nil, err
		//	}
		//	vn2, err := strconv.ParseFloat(string(split_line[2]), 32)
		//	if err != nil {
		//		return nil, err
		//	}
		//}
		//if string(bytes[0:1]) == "vt" {
		//	vt1, err := strconv.ParseFloat(string(split_line[1]), 32)
		//	if err != nil {
		//		return nil, err
		//	}
		//	vt2, err := strconv.ParseFloat(string(split_line[2]), 32)
		//	if err != nil {
		//		return nil, err
		//	}
		//}

	}
	mesh, err := new_mesh(positions, indices)
	if err != nil {
		return nil, err
	}

	return mesh, nil
}
