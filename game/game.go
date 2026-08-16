package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matheusrb95/gopher-survival/internal/core"
)

const rotationSpeed = 0.02

type Game struct {
	engine *core.Engine
	logo   *core.Node2D
}

func (g *Game) Update() error {
	g.logo.SetRotation(g.logo.GetRotation() + rotationSpeed)

	if g.logo.GetRotation() >= 2*math.Pi {
		g.logo.SetRotation(0)
	}

	return g.engine.Update()
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.engine.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.engine.Layout(outsideWidth, outsideHeight)
}
