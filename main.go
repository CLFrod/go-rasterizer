package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	// "github.com/hajimehoshi/ebiten/v2/ebitenutil"

	mgl "github.com/go-gl/mathgl/mgl32"
)

const (
	W = 1280
	H = 720
)

type Game struct{}

func (g *Game) Update() error {

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	const WI, HI int = 400, 400
	frame := ebiten.NewImage(WI, HI)
	pixels := make([]byte, 4*WI*HI)
	//green := [4]byte{255, 255, 0, 255}
	v0 := mgl.Vec2{200, 50}
	v1 := mgl.Vec2{300, 224}
	v2 := mgl.Vec2{100, 223}

	yMin, xMin, yMax, xMax := get_triangle_bbox(v0, v1, v2)
	fill_triangle(v0, v1, v2, yMin, xMin, yMax, xMax, pixels, WI)

	//print(green)
	frame.WritePixels(pixels)
	op := &ebiten.DrawImageOptions{}
	screen.DrawImage(frame, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 400, 400
}

func main() {
	//ebiten.SetWindowSize(W, H)
	//ebiten.SetWindowTitle("Hello, World!")
	//if err := ebiten.RunGame(&Game{}); err != nil {
	//	log.Fatal(err)
	//}
}
