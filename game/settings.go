package game

type settings struct {
	ScreenWidth  int
	ScreenHeight int
	TileSize     int
}

var Settings = settings{
	ScreenWidth:  640,
	ScreenHeight: 480,
	TileSize:     16,
}
