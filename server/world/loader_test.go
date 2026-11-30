package world

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-gl/mathgl/mgl64"
)

// tickingEntityType opens entities that count their ticks.
type tickingEntityType struct {
	testEntityType
	ticks *atomic.Int64
}

func (t tickingEntityType) Open(_ *Tx, handle *EntityHandle, data *EntityData) Entity {
	return &tickingEntity{testEntity: testEntity{handle: handle, data: data}, ticks: t.ticks}
}

type tickingEntity struct {
	testEntity
	ticks *atomic.Int64
}

func (e *tickingEntity) Tick(*Tx, int64) { e.ticks.Add(1) }

// TestPassiveLoaderDoesNotKeepTheWorldTicking verifies that a world viewed only by a passive loader stops
// ticking after its first tick and ticks no entity in the chunks it views, and that an ordinary loader added
// beside it ticks both again.
func TestPassiveLoaderDoesNotKeepTheWorldTicking(t *testing.T) {
	w := Config{}.New()
	defer w.Close()

	current := func() int64 {
		w.set.Lock()
		defer w.set.Unlock()
		return w.set.CurrentTick
	}
	ticks := &atomic.Int64{}
	pos := mgl64.Vec3{8, 4, 8}
	h := EntitySpawnOpts{Position: pos}.New(tickingEntityType{ticks: ticks}, testEntityConfig{})
	<-w.exec(func(tx *Tx) { tx.AddEntity(h) })

	load := func(l *Loader) {
		for range 20 {
			<-w.exec(func(tx *Tx) {
				l.Move(tx, pos)
				l.Load(tx, 9)
			})
			time.Sleep(time.Second / 20)
		}
	}
	passive := NewPassiveLoader(1, w, NopViewer{})
	load(passive)

	tick, entity := current(), ticks.Load()
	time.Sleep(time.Second / 2)
	if got := current(); got != tick {
		t.Fatalf("a world viewed only passively ticked from %v to %v", tick, got)
	}
	if got := ticks.Load(); got != entity {
		t.Fatalf("an entity viewed only passively ticked %v times", got-entity)
	}

	active := NewLoader(1, w, NopViewer{})
	load(active)
	tick, entity = current(), ticks.Load()
	time.Sleep(time.Second / 2)
	if got := current(); got <= tick {
		t.Fatalf("a world with an ordinary loader did not tick: %v then %v", tick, got)
	}
	if got := ticks.Load(); got <= entity {
		t.Fatal("an entity viewed by an ordinary loader did not tick")
	}
}
