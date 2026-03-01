package main

import (
	"math"
)

type vec4[T any] struct {
	x, y, z, w T
}

type vec3[T any] struct {
	x, y, z T
}

// Vec 2 Definition and Functions:
type vec2[T any] struct {
	x, y T
}

func dot_v3_float(a vec3[float32], b vec3[float32]) float32 {
	return a.x*b.x + a.y*b.y + a.z*b.z
}

// Function to get the cross product of two float32 vec3s
func cross_v3(a vec3[float32], b vec3[float32]) vec3[float32] {
	return vec3[float32]{
		x: (a.y * b.z) - (a.z * b.y),
		y: (a.z * b.x) - (a.x * b.z),
		z: (a.x * b.y) - (a.y * b.x),
	}
}

func normalize_v3(a *vec3[float32]) bool {
	magnitude := magnitude_v3(*a)
	if magnitude == float32(0) {
		return false
	}
	inv := 1.0 / magnitude
	a.x *= inv
	a.y *= inv
	a.z *= inv
	return true
}

func magnitude_v3(a vec3[float32]) float32 {
	return float32(math.Sqrt(float64((a.x * a.x) + (a.y * a.y) + (a.z * a.z))))
}

func dot_v2_int(a vec2[int], b vec2[int]) int {
	return a.x*b.x + a.y*b.y
}

func perp_v2_int(a vec2[int]) vec2[int] {
	return vec2[int]{a.y, -a.x}
}

func subtract_v2_int(a vec2[int], b vec2[int]) vec2[int] {
	return vec2[int]{a.x - b.x, a.y - b.y}
}

func add_v2_int(a vec2[int], b vec2[int]) vec2[int] {
	return vec2[int]{a.x + b.x, a.y + b.y}
}

// Render Specific functions

// Checks if a point is to the right of a vector a -> b
func is_point_right_of_line(a vec2[int], b vec2[int], p vec2[int]) bool {
	// get line from a -> b, and then get its righthanded perpendicular vector
	var ab vec2[int] = subtract_v2_int(b, a)
	var perp_ab vec2[int] = perp_v2_int(ab)

	// get line from a -> p
	var ap vec2[int] = subtract_v2_int(p, a)

	// get magnitude
	magnitude := dot_v2_int(ap, perp_ab)

	return magnitude <= 0
}

// checks if a point p is within a triangle
func is_point_in_triangle(a vec2[int], b vec2[int], c vec2[int], p vec2[int]) bool {
	ab := is_point_right_of_line(a, b, p)
	bc := is_point_right_of_line(b, c, p)
	ca := is_point_right_of_line(c, a, p)

	return ab && bc && ca
}

// Gives exact pixel position in pixel byte arr
func pixel_to_arr_pos(pixel vec2[int], WI int) int {
	y_down := pixel.y * WI

	// 4 because of rgba pixel len
	return (pixel.x + y_down) * 4
}

func get_triangle_bbox(v0, v1, v2 vec2[int]) (yMin, xMin, yMax, xMax int) {
	// T,L,B,R
	xmin := math.Min(math.Min(float64(v0.x), float64(v1.x)), float64(v2.x))
	xmax := math.Max(math.Max(float64(v0.x), float64(v1.x)), float64(v2.x))

	ymin := math.Min(math.Min(float64(v0.y), float64(v1.y)), float64(v2.y))
	ymax := math.Max(math.Max(float64(v0.y), float64(v1.y)), float64(v2.y))

	xMin = int(math.Floor(xmin))
	yMin = int(math.Floor(ymin))
	xMax = int(math.Ceil(xmax))
	yMax = int(math.Ceil(ymax))

	return
}

// colors a set pixel in a pixel arr
func color_pixel(pixel vec2[int], color [4]byte, pixels []byte, WI int) {
	pos := pixel_to_arr_pos(pixel, WI)
	pixels[pos] = color[0]
	pixels[pos+1] = color[1]
	pixels[pos+2] = color[2]
	pixels[pos+3] = color[3]
}

// Test func to fill triangle w color
func fill_triangle(v0, v1, v2 vec2[int], yMin, xMin, yMax, xMax int, pixels []byte, WI int) {
	green := [4]byte{0, 255, 255, 255}
	// y-loop
	for y := yMin; y < yMax; y++ {
		// x-loop
		for x := xMin; x < xMax; x++ {
			candidate_pixel := vec2[int]{x, y}
			if is_point_in_triangle(v0, v1, v2, candidate_pixel) {
				color_pixel(candidate_pixel, green, pixels, WI)
			}
		}
	}
}
