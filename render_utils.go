package main

import (
	"math"

	mgl "github.com/go-gl/mathgl/mgl32"
)

type Scene struct {
}

type Group struct {
}

// Checks if a point is to the right of a vector a -> b
func is_point_right_of_line(a mgl.Vec2, b mgl.Vec2, p mgl.Vec2) bool {
	// get line from a -> b, and then get its righthanded perpendicular vector
	var ab mgl.Vec2 = b.Sub(a)
	var perp_ab mgl.Vec2 = mgl.Vec2{ab.Y(), -ab.X()}

	// get line from a -> p
	var ap mgl.Vec2 = p.Sub(a)

	// get magnitude
	magnitude := ap.Dot(perp_ab)

	return magnitude <= 0
}

// checks if a point p is within a triangle
func is_point_in_triangle(a mgl.Vec2, b mgl.Vec2, c mgl.Vec2, p mgl.Vec2) bool {
	ab := is_point_right_of_line(a, b, p)
	bc := is_point_right_of_line(b, c, p)
	ca := is_point_right_of_line(c, a, p)

	return ab && bc && ca
}

// Gives exact pixel position in pixel byte arr
func pixel_to_arr_pos(pixel mgl.Vec2, WI int) int {
	y_down := int(pixel.Y()) * WI

	// 4 because of rgba pixel len
	return (int(pixel.X()) + y_down) * 4
}

func get_triangle_bbox(v0, v1, v2 mgl.Vec2) (yMin, xMin, yMax, xMax int) {
	// T,L,B,R
	xmin := math.Min(math.Min(float64(v0.X()), float64(v1.X())), float64(v2.X()))
	xmax := math.Max(math.Max(float64(v0.X()), float64(v1.X())), float64(v2.X()))

	ymin := math.Min(math.Min(float64(v0.Y()), float64(v1.Y())), float64(v2.Y()))
	ymax := math.Max(math.Max(float64(v0.Y()), float64(v1.Y())), float64(v2.Y()))

	xMin = int(math.Floor(xmin))
	yMin = int(math.Floor(ymin))
	xMax = int(math.Ceil(xmax))
	yMax = int(math.Ceil(ymax))

	return
}

// colors a set pixel in a pixel arr
func color_pixel(pixel mgl.Vec2, color [4]byte, pixels []byte, WI int) {
	pos := pixel_to_arr_pos(pixel, WI)
	pixels[pos] = color[0]
	pixels[pos+1] = color[1]
	pixels[pos+2] = color[2]
	pixels[pos+3] = color[3]
}

// Test func to fill triangle w color
func fill_triangle(v0, v1, v2 mgl.Vec2, yMin, xMin, yMax, xMax int, pixels []byte, WI int) {
	green := [4]byte{0, 255, 255, 255}
	// y-loop
	for y := yMin; y < yMax; y++ {
		// x-loop
		for x := xMin; x < xMax; x++ {
			candidate_pixel := mgl.Vec2{float32(x), float32(y)}
			if is_point_in_triangle(v0, v1, v2, candidate_pixel) {
				color_pixel(candidate_pixel, green, pixels, WI)
			}
		}
	}
}
