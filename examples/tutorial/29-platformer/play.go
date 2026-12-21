//engine:simulation

package main

import (
	"github.com/gravitton/ecs"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

const (
	lives       = 3
	bannerTicks = 90
	hashCell    = 2 * tileSize
)

// The actions the play and the menus bind.
const (
	_ input.Action = iota
	moveLeft
	moveRight
	jump
	fire
	openPause
	// back leaves a menu for the scene below it.
	back
)

var (
	heroSize  = geom.Sz(10.0, 14.0)
	slimeSize = geom.Sz(12.0, 10.0)
	coinSize  = geom.Sz(8.0, 8.0)
	shotSize  = geom.Sz(4.0, 2.0)
)

// play is a run through the levels, one at a time: its bindings, the broad phase and its pairs,
// the camera of its last draw and the outlines of the overlay; the level it starts from; its state, which it snapshots, the world of the hero, the slimes, the coins and
// the shots and the status of the run; and the mappers that make them and the queries its systems
// range, kept from one tick to the next.
type play struct {
	game     *game
	bindings input.Bindings
	hash     *spatial.Hash[ecs.Entity, float64]
	pairs    []spatial.Pair[ecs.Entity]
	seen     draw.Camera
	outlines draw.Path
	first    int

	lightsCanvas, caveCanvas         engine.Canvas
	lightsView, caveView, screenView engine.View

	world  *ecs.World
	status status

	heroes   *ecs.Mapper4[body, look, hero, heavy]
	slimes   *ecs.Mapper4[body, look, slime, heavy]
	coins    *ecs.Mapper3[body, look, coin]
	shots    *ecs.Mapper2[body, shot]
	bodies   *ecs.Query1[body]
	falling  *ecs.Query1[body]
	crawling *ecs.Query2[body, look]
	turning  *ecs.Query2[body, look]
	flying   *ecs.Query2[body, shot]
	player   *ecs.Query3[body, look, hero]
}

// status is where a run stands: the number of its level, from zero, the coins collected and the
// lives left in it, the ticks its name is still shown for, the level the console asked for, one
// more than its number so zero asks for none, the hero, and the point the camera looks at.
type status struct {
	number  int
	coins   int
	lives   int
	banner  int
	pending int
	hero    ecs.Entity
	camera  engine.Interpolated[geom.Point[float64]]
}

// newPlay returns the play of the game, which starts from its first level once it enters, its
// commands on the console and its bodies on the overlay.
func newPlay(g *game) *play {
	w := ecs.NewWorld()
	p := &play{
		game:     g,
		hash:     spatial.NewHash[ecs.Entity](float64(hashCell)),
		world:    w,
		heroes:   ecs.NewMapper4[body, look, hero, heavy](w),
		slimes:   ecs.NewMapper4[body, look, slime, heavy](w),
		coins:    ecs.NewMapper3[body, look, coin](w),
		shots:    ecs.NewMapper2[body, shot](w),
		bodies:   ecs.NewQuery1[body](w),
		falling:  ecs.NewQuery1[body](w).With[heavy](),
		crawling: ecs.NewQuery2[body, look](w).With[slime](),
		turning:  ecs.NewQuery2[body, look](w).With[coin](),
		flying:   ecs.NewQuery2[body, shot](w),
		player:   ecs.NewQuery3[body, look, hero](w),
	}
	p.bindings.BindKeys(moveLeft, input.KeyArrowLeft, input.KeyA)
	p.bindings.BindKeys(moveRight, input.KeyArrowRight, input.KeyD)
	p.bindings.BindKeys(jump, input.KeySpace, input.KeyArrowUp, input.KeyW)
	p.bindings.BindKeys(fire, input.KeyX, input.KeyJ)
	p.bindings.BindKeys(openPause, input.KeyEscape)
	p.bindings.BindGamepad(moveLeft, input.GamepadButtonDpadLeft)
	p.bindings.BindGamepad(moveRight, input.GamepadButtonDpadRight)
	p.bindings.BindGamepad(jump, input.GamepadButtonSouth)
	p.bindings.BindGamepad(fire, input.GamepadButtonWest)
	p.bindings.BindGamepad(openPause, input.GamepadButtonStart)

	g.tools.overlay.Add(p)
	g.tools.console.Register("level", p.askLevel)
	g.tools.console.Register("lives", p.setLives)

	return p
}

// from returns the play set to start from the level of the number once it enters.
func (p *play) from(number int) *play {
	p.first = number

	return p
}

func (p *play) Bindings() *input.Bindings {
	return &p.bindings
}

func (p *play) Snapshot(visit func(pointer any)) {
	p.world.Snapshot(visit)
	visit(&p.status)
}

// Enter starts the level the play was set to start from with the tune of the caves, and pushes the
// debug tools over the play, each keeping it ticking and drawn beneath, the console above the
// overlay so it takes the keys first.
func (p *play) Enter(context *engine.Context) error {
	p.begin(p.first)
	p.game.playTune(p.game.tunes.cave)
	for _, tool := range []engine.Scene{p.game.tools.overlay, p.game.tools.console} {
		context.Scenes.Push(tool, engine.KeepBelowTicking|engine.KeepBelowDrawn)
	}

	return nil
}

func (p *play) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(openPause) {
		context.Scenes.Push(newPause(p.game), engine.KeepBelowDrawn)
		return
	}
	p.restart()

	p.control(context)
	p.patrol()
	p.fall()
	p.fly()
	p.collide()
	p.endanger()
	p.animate()
	p.follow()
	p.status.banner = max(p.status.banner-1, 0)
	p.finish(context)
}

// begin empties the world and fills it from the level of the number: the hero at its start, the
// slimes and the coins at theirs, the lives whole, the camera on the hero and the name of the level
// shown.
func (p *play) begin(number int) {
	p.world.DeleteBatch(p.bodies.Batch())
	p.status = status{number: number, lives: lives, banner: bannerTicks}

	l := p.level()
	p.status.hero = p.heroes.New(bodyOn(l.start, heroSize), look{}, hero{}, heavy{})
	for _, foot := range l.slimes {
		p.slimes.New(bodyOn(foot, slimeSize), look{}, slime{}, heavy{})
	}
	for _, foot := range l.coins {
		p.coins.New(bodyOn(foot.Add(geom.Vec(0, -coinSize.Height/2)), coinSize), look{}, coin{})
	}
	p.status.camera.Reset(p.focus())
}

// level returns the level played, as its file was last loaded, so a level changed while it is
// played is played on as it is now.
func (p *play) level() level {
	return p.game.level(p.status.number)
}

// restart begins a level again where the run asks for it: the level the console asked for, and the
// level a hero out of lives died in.
func (p *play) restart() {
	switch {
	case p.status.pending > 0:
		p.begin(p.status.pending - 1)
	case p.status.lives == 0:
		p.begin(p.status.number)
	}
}

// follow moves the camera halfway to the hero, kept within the level.
func (p *play) follow() {
	p.status.camera.Set(p.status.camera.Current().Lerp(p.focus(), 0.5))
}

// focus returns the point the camera comes to rest at: the hero, as near as the edges of the level
// let the view come.
func (p *play) focus() geom.Point[float64] {
	b, _, _ := p.player.Get(p.status.hero)

	return draw.Camera{Center: b.box().Center()}.Clamp(view.Size().Int(), p.level().bounds()).Center
}

// finish ends the level once the hero reaches the column of its flag: the level is cleared in the
// profile, which is written to its file, and the next begins, or the title returns after the last.
func (p *play) finish(context *engine.Context) {
	b, _, _ := p.player.Get(p.status.hero)
	if !b.box().IntersectsBox(p.level().goal()) {
		return
	}

	g := p.game
	g.sound(g.sounds.win)
	next := p.status.number + 1
	if next > g.profile.cleared {
		g.profile.cleared = next
		context.Saves.Write(profileName, g.profile.encoder())
	}

	if next == levelCount {
		context.Scenes.Reset(g.title.after("EVERY CAVE CLEARED"))
		return
	}
	p.begin(next)
}
