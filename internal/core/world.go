package core

import "github.com/hajimehoshi/ebiten/v2"

type World struct {
	rootScene SceneNode
}

func NewWorld() *World {
	return &World{rootScene: NewNode("root")}
}

func (w *World) AddNodeToDefaultLayer(node SceneNode) {
	w.rootScene.AddChildren(node)
}

func (w *World) Update() {
	w.updateNode(w.rootScene)
}

func (w *World) updateNode(node SceneNode) {
	if node == nil {
		return
	}

	for _, child := range node.GetChildren() {
		w.updateNode(child)
	}
}

func (w *World) Draw(target *ebiten.Image) {
	w.drawNodes(w.rootScene, ebiten.GeoM{}, target)
}

func (w *World) drawNodes(node SceneNode, parentGeoM ebiten.GeoM, target *ebiten.Image) {
	if node == nil {
		return
	}

	if drawable, ok := node.(Drawable); ok {
		op := &ebiten.DrawImageOptions{}
		op.GeoM = buildGeoMFromTransform(drawable.GetWorldTransform())
		drawable.Draw(target, op)
	}

	for _, child := range node.GetChildren() {
		w.drawNodes(child, ebiten.GeoM{}, target)
	}
}

func (w *World) RemoveNode(node SceneNode) bool {
	parent := node.GetParent()
	if parent == nil {
		return false
	}

	if !parent.DetachChild(node) {
		return false
	}

	node.AttachParent(nil)

	return true
}

func buildGeoMFromTransform(t Transform) ebiten.GeoM {
	g := ebiten.GeoM{}
	pivot := t.GetPivot()
	pos := t.GetPosition()
	scale := t.GetScale()
	rot := t.GetRotation()

	g.Translate(-pivot.X(), -pivot.Y())
	g.Scale(scale.X(), scale.Y())
	g.Rotate(rot)
	g.Translate(pos.X(), pos.Y())

	return g
}
