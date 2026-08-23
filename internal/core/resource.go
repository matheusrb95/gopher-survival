package core

import (
	"bytes"
	"image"
	"io/fs"
	"log"

	_ "image/jpeg"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type ResourceManager struct {
	textures map[string]*ebiten.Image
	fsys     fs.FS
}

func NewResourceManager() *ResourceManager {
	return &ResourceManager{
		textures: make(map[string]*ebiten.Image),
	}
}

func (r *ResourceManager) UseEmbeddedFS(fsys fs.FS) {
	r.fsys = fsys
}

func (r *ResourceManager) LoadTexture(path, name string) {
	var img *ebiten.Image
	var err error

	if r.fsys != nil {
		data, err := fs.ReadFile(r.fsys, path)
		if err != nil {
			log.Fatalf("failed to read embedded texture %q at %q: %v", name, path, err)
		}

		decoded, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			log.Fatalf("failed to decode texture %q: %v", name, err)
		}

		img = ebiten.NewImageFromImage(decoded)
	} else {
		path = ResolveAssetPath(path)
		img, _, err = ebitenutil.NewImageFromFile(path)
		if err != nil {
			log.Fatalf("failed to load texture %q from %q: %v", name, path, err)
		}
	}

	r.textures[name] = img
}

func (r *ResourceManager) GetTexture(name string) (*ebiten.Image, bool) {
	tex, ok := r.textures[name]
	return tex, ok
}
