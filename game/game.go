package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matheusrb95/gopher-survival/internal/core"
)

const rotationSpeed = 0.02

type Game struct {
	engine *core.Engine
	player *Player
}

func NewGame() *Game {
	engine := core.NewEngine()
	rm := core.NewResourceManager()

	loadTextures(rm)

	world := engine.World()

	setupTilemap(world, rm)

	player := NewPlayer(world, rm, float64(Settings.ScreenWidth/2), float64(Settings.ScreenHeight/2))

	return &Game{engine: engine, player: player}
}

func Run() error {
	g := NewGame()

	ebiten.SetWindowSize(Settings.ScreenWidth, Settings.ScreenHeight)
	ebiten.SetWindowTitle("Chapter 3: Resource Manager, Layers, Sprites")

	return ebiten.RunGame(g)
}

func (g *Game) Update() error {
	return g.engine.Update()
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.engine.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.engine.Layout(outsideWidth, outsideHeight)
}
