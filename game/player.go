package game

import "github.com/matheusrb95/gopher-survival/internal/core"

const (
	playerNodeName        = "player"
	playerSpriteName      = "player_sprite"
	playerSpriteLayer     = 0
	playerWorldLayerIndex = 1
)

type Player struct {
	core.Node2D
}

func NewPlayer(world *core.World, rm *core.ResourceManager, centerX, centerY float64) *Player {
	p := &Player{
		Node2D: *core.NewNode2D(playerNodeName),
	}

	p.SetPosition(centerX, centerY)

	playerTex, _ := rm.GetTexture(playerTextureKey)

	sprite := core.NewSprite(playerSpriteName, playerTex, playerSpriteLayer, true)
	sprite.SetPosition(0, 0)
	sprite.SetScale(1, 1)

	p.AddChildren(sprite)

	world.AddNodeToLayer(p, playerWorldLayerIndex)

	return p
}
