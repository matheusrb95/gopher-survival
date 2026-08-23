package game

import (
	"github.com/matheusrb95/gopher-survival/assets"
	"github.com/matheusrb95/gopher-survival/internal/core"
)

const (
	floorTextureKey  = "floor_tile"
	playerTextureKey = "player"
	floorName        = "floor"
	floorLayerIndex  = 0
)

func loadTextures(rm *core.ResourceManager) {
	if rm == nil {
		return
	}

	rm.UseEmbeddedFS(assets.FS)
	rm.LoadTexture(assets.FloorTile, floorTextureKey)
	rm.LoadTexture(assets.Player, playerTextureKey)
}

func setupTilemap(world *core.World, rm *core.ResourceManager) {
	if world == nil || rm == nil {
		return
	}

	tex, _ := rm.GetTexture(floorTextureKey)
	if tex == nil {
		return
	}

	floor := core.NewSprite(floorName, tex, floorLayerIndex, false)
	floor.SetPosition(0, 0)
	floor.SetPivot(0, 0)

	b := tex.Bounds()
	tw, th := float64(b.Dx()), float64(b.Dy())
	if tw > 0 && th > 0 {
		floor.SetScale(float64(Settings.ScreenWidth)/tw, float64(Settings.ScreenHeight)/th)
	}

	world.AddNodeToLayer(floor, floorLayerIndex)
}
