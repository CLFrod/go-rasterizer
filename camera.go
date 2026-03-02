package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"gonum.org/v1/gonum/mat"
)

type CameraType string

const (
	PerpectiveType CameraType = "Perspective"
	OrthoType      CameraType = "Orthographic"
)

type Camera interface {
	get_view_mat() mat.Dense
	get_pp_mat() mat.Dense
	translate()
	rotate()
	look_at()
	get_type() CameraType
}

type OrthoCamera struct {
	pos vec3[float32]

	// x: pitch
	// y: yaw
	// z: roll
	orientation vec3[float32]
	viewport_w  int
	viewport_h  int
	near        float32
	far         float32
}

type PerspectiveCamera struct {
	pos vec3[float32]

	// x: pitch
	// y: yaw
	// z: roll
	orientation vec3[float32]

	viewport_w int
	viewport_h int

	fov uint16

	tan_lookup_table []float64
}

func create_camera(x, y, z float32, viewport_w int, viewport_h int) PerspectiveCamera {
	return PerspectiveCamera{pos: vec3[float32]{x, y, z}, orientation: vec3[float32]{0, 0, 0}, viewport_w: viewport_w, viewport_h: viewport_h, tan_lookup_table: createTanLookupTable()}
}

func radians(degrees float64) float64 {
	return degrees * (math.Pi / 180)
}

func createTanLookupTable() []float64 {
	lookup_table := make([]float64, 255)
	for i := range 255 {
		lookup_table[i] = math.Tan(radians(float64(i) / 2))
	}
	return lookup_table
}

func createTanLookupFile() error {
	lookup_table := createTanLookupTable()
	dir, err := os.Getwd()
	if err != nil {
		log.Printf("Error getting current working directory: %s", err.Error())
		return err
	}

	var tan_lookup_file string = filepath.Join(dir, "tan_table.txt")
	_, file_err := os.Stat(tan_lookup_file)
	if file_err != nil {
		os.Create(tan_lookup_file)
	}
	var sb strings.Builder
	sb.WriteString("[\n")
	for i := range len(lookup_table) {
		if ((i + 1) % 8) == 0 {
			sb.WriteString("\n")
		}
		fmt.Fprintf(&sb, "%f,", lookup_table[i])
	}
	sb.WriteString("\n]")

	write_err := os.WriteFile(tan_lookup_file, []byte(sb.String()), 0644)
	return write_err
}

// Keeps angles between [-180, 180]
func normalize_angle(angle float32) float32 {
	angle_mod := math.Mod(float64(angle)+180, 360)
	if angle_mod < 0 {
		angle_mod += 360
	}
	return float32(angle_mod - 180)
}

// TODO: Implement PerspectiveCamera and OrthographicCamera
// use as reference
func (cam *PerspectiveCamera) rotate(x, y, z float32) {
	cam.orientation.x = normalize_angle((cam.orientation.x + x))
	cam.orientation.y = normalize_angle((cam.orientation.y + y))
	cam.orientation.z = normalize_angle((cam.orientation.z + z))
}

func (cam *PerspectiveCamera) set_fov(fov uint16) {
	if (fov > uint16(255)) || (fov < 1) {
		return
	}
	cam.fov = uint16(fov)
}

func (cam *PerspectiveCamera) get_pp_mat() mat.Dense {
	// TODO: finish this shit
	f := 1 / cam.tan_lookup_table[cam.fov]
	print(f)
	var data []float64 = make([]float64, 12)
	return *mat.NewDense(3, 3, data)
}

func (cam *PerspectiveCamera) translate(x, y, z float32) {
	cam.pos.x += x
	cam.pos.y += y
	cam.pos.z += z
}
