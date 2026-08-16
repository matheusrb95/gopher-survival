package game

import (
	"bytes"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matheusrb95/gopher-survival/assets"
	"github.com/matheusrb95/gopher-survival/internal/core"
)

func Run() error {
	decoded, _, err := image.Decode(bytes.NewReader(assets.GopherPNG))
	if err != nil {
		return fmt.Errorf("decode embedded gopher image: %w", err)
	}
	img := ebiten.NewImageFromImage(decoded)

	engine := core.NewEngine()
	world := engine.World()

	logo := core.NewNode2D("logo")
	logo.SetPosition(320, 240)
	sprite := core.NewSprite("gopher", img, 0, true)
	sprite.SetPosition(0, 0)
	logo.AddChildren(sprite)
	world.AddNodeToDefaultLayer(logo)

	ebiten.SetWindowSize(Settings.ScreenWidth, Settings.ScreenHeight)
	ebiten.SetWindowTitle("Chapter 2: Schene Graph Framework")

	game := &Game{engine: engine, logo: logo}

	return ebiten.RunGame(game)
}
