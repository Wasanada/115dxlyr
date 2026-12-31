package tutorial

import (
	"context"
	"dnflocal/internal/catalog"
	"dnflocal/internal/characters"
	"dnflocal/internal/pvf"
	"encoding/binary"
	"path/filepath"
	"testing"
)

func TestDeathPacketsNotifiesOnLevelUpOnly(t *testing.T) {
	ctx := context.Background()
	store, err := characters.Open(filepath.Join(t.TempDir(), "level-up.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err = store.OpenGameplay(ctx); err != nil {
		t.Fatal(err)
	}
	role, err := store.Create(ctx, "LevelUpTest", 16, make([]byte, 12))
	if err != nil {
		t.Fatal(err)
	}

	g := tutorialOrdinaryGameplay([][7]int32{{1, 200, 0, 0, 0, 0, 0}})
	g.ExperienceThresholds = []uint64{100, 300}
	g.MonsterExperience = map[uint16]uint64{5: 100}
	rates := []pvf.Token{tutorialTag("[monster exp bonusrate]")}
	rates = append(rates, tutorialOnes(1)...)
	rates = append(rates, tutorialTag("[dungeon difficulty exp bonusrate]"))
	rates = append(rates, tutorialOnes(1)...)
	g.Rules["etc/(r)serverparameter.etc"] = catalog.Script{Path: "etc/(r)serverparameter.etc", Cells: rates}
	sp := append([]pvf.Token{tutorialTag("[sp table]")}, tutorialInts(1, 10, 2, 10, 3, 10)...)
	g.Rules["etc/sptable.etc"] = catalog.Script{Path: "etc/sptable.etc", Cells: sp}
	g.Monsters[500] = catalog.MonsterDefinition{ID: 500}

	const seed = 160 // level 2, below the level-3 threshold at 300
	if _, _, err = store.AddExperience(ctx, role.ID, "seed", seed, g.Level); err != nil {
		t.Fatal(err)
	}

	levelUps := 0
	s := &Session{
		Normal:     true,
		Actor:      7,
		Role:       role.ID,
		Store:      store,
		Gameplay:   g,
		Room:       catalog.Room{ID: 77, Monsters: []catalog.Monster{{}, {}, {}, {}, {}, {Template: 500, Level: 5}}},
		Dungeon:    catalog.Dungeon{ID: 88},
		dropRandom: &tutorialZeroRandom{},
		OnLevelUp:  func() { levelUps++ },
	}
	request := make([]byte, 6)
	binary.LittleEndian.PutUint16(request[4:], s.Actor)

	// 160 + 100 = 260: the persisted level stays 2, so no refresh is requested.
	s.Run = "kill-below-threshold"
	packets, err := s.DeathPackets(4101, request, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(packets) != 3 || packets[2].ID != 37 || levelUps != 0 {
		t.Fatalf("below-threshold kill: packets=%+v level-ups=%d", packets, levelUps)
	}

	// 260 + 100 = 360: the persisted level rises to 3 and the owner is notified.
	s.Run = "kill-crosses-threshold"
	if _, err = s.DeathPackets(4101, request, nil); err != nil {
		t.Fatal(err)
	}
	if levelUps != 1 {
		t.Fatalf("level-up callbacks=%d want 1", levelUps)
	}
	total, err := store.TotalExperience(ctx, role.ID)
	if err != nil {
		t.Fatal(err)
	}
	if total != 360 || g.Level(total) != 3 {
		t.Fatalf("total=%d level=%d want total=360 level=3", total, g.Level(total))
	}

	// Replaying the same reward event must neither grant XP nor refresh twice.
	if _, err = s.DeathPackets(4101, request, nil); err != nil {
		t.Fatal(err)
	}
	if after, err := store.TotalExperience(ctx, role.ID); err != nil {
		t.Fatal(err)
	} else if after != total {
		t.Fatalf("replay changed total from %d to %d", total, after)
	}
	if levelUps != 1 {
		t.Fatalf("replay fired level-up callback again: %d", levelUps)
	}
}
