package tutorial

import (
	"context"
	"dnflocal/internal/catalog"
	"dnflocal/internal/gamewire"
	"encoding/binary"
	"fmt"
)

type Drop struct {
	Gold          uint32
	Map, Template uint32
	Count         uint32 // Zero means a single item for ordinary, non-batched drops.
	Definition    *catalog.Item
	Order         bool
	Collected     bool
	BagSlot       uint16
	SceneSlot     uint16
}

// AllocateSceneDrop reserves an object key and display slot. Activity drops
// share this namespace even when they never enter the ordinary inventory.
func (s *Session) AllocateSceneDrop() (uint32, uint16, error) {
	if s.NextDrop == 0 {
		s.NextDrop = 8192
	}
	if s.NextSceneSlot == 0 {
		s.NextSceneSlot = 1
	}
	if s.NextSceneSlot > uint32(^uint16(0)) {
		return 0, 0, fmt.Errorf("scene drop slot range exhausted")
	}
	object := s.NextDrop
	slot := uint16(s.NextSceneSlot)
	s.NextDrop++
	s.NextSceneSlot++
	return object, slot, nil
}

func (s *Session) DeathPackets(entity uint16, request, empty []byte) ([]Packet, error) {
	if s.Order != nil {
		return s.orderDeath(entity, empty)
	}
	body := empty
	var xpPacket []byte
	if s.Gameplay != nil && !s.Raid && !s.CinematicOnly {
		m := s.Room.Monsters[entity-4096]
		def := s.Gameplay.Monsters[m.Template]
		var templates []uint32
		if def.TutorialItem != 0 && !s.Odyssey {
			templates = append(templates, def.TutorialItem)
		}
		// Old 1.1.0 consumes a monster's [item] block once through
		// DropSources.Monsters (weighted Choose in RollOrdinary / stage78 G3).
		// def.Drops is retained for catalog display only and must not be rolled
		// here, otherwise the same [item] block is settled twice.
		var scene []gamewire.SceneItem
		if s.Normal && len(request) >= 6 && binary.LittleEndian.Uint16(request[4:]) == s.Actor {
			var rewards []catalog.OrdinaryReward
			var e error
			if s.Odyssey {
				if s.odysseyMaze == nil {
					return nil, fmt.Errorf("missing odyssey scene")
				}
				if !s.Completed && !s.odysseyMaze.NonBlocking[s.Room.ID][entity] {
					rewards, e = s.OdysseyDrops.Roll(*s.Gameplay, s.Dungeon, *s.odysseyMaze, m, s.dropRandom)
				}
			} else {
				rewards, e = s.Gameplay.RollMonsterRewardsInDungeonWithRandom(m, s.Dungeon.Difficulty, !s.Dungeon.ExcludeGoldDrop, s.Dungeon, s.dropRandom)
			}
			if e != nil {
				return nil, e
			}
			for _, reward := range rewards {
				if reward.Item != 0 {
					templates = append(templates, reward.Item)
					continue
				}
				if reward.Count == 0 {
					continue
				}
				object, sceneSlot, e := s.AllocateSceneDrop()
				if e != nil {
					return nil, e
				}
				if s.Drops == nil {
					s.Drops = map[uint32]Drop{}
				}
				s.Drops[object] = Drop{Map: s.Room.ID, Gold: reward.Count, SceneSlot: sceneSlot}
				row := gamewire.SceneGoldRecord(sceneSlot, reward.Count)
				scene = append(scene, gamewire.SceneItem{Object: object, Owner: s.Actor, Record: row})
			}
		}
		for _, template := range templates {
			item, ok := s.Gameplay.Items[template]
			if !ok {
				return nil, fmt.Errorf("direct item definition missing")
			}
			object, sceneSlot, e := s.AllocateSceneDrop()
			if e != nil {
				return nil, e
			}
			if s.Drops == nil {
				s.Drops = map[uint32]Drop{}
			}
			s.Drops[object] = Drop{Map: s.Room.ID, Template: item.ID, SceneSlot: sceneSlot}
			row := gamewire.EquipmentRecord(sceneSlot, item.ID, item.Durability)
			if item.Stackable {
				binary.LittleEndian.PutUint32(row[6:], 1)
			}
			scene = append(scene, gamewire.SceneItem{Object: object, Owner: s.Actor, Record: row})
		}
		if len(scene) > 0 {
			body = gamewire.MonsterDrops(entity, scene)
		}

		// Scene-script removals use killer ffff and do not pay combat experience.
		// A dungeon that declares [disable exp] pays none at all: the source uses
		// it on every odyssey tier, where the level is granted by the tier table
		// rather than by combat.
		if s.Store != nil && !s.Dungeon.NoExperience && len(request) >= 6 && binary.LittleEndian.Uint16(request[4:]) == s.Actor {
			delta, e := s.Gameplay.MonsterXPAtDifficulty(m, s.Dungeon.Difficulty)
			if e != nil {
				return nil, e
			}
			delta = s.Store.CombatXP(context.Background(), s.Role, delta)
			previousTotal, e := s.Store.TotalExperience(context.Background(), s.Role)
			if e != nil {
				return nil, e
			}
			total, _, e := s.Store.AddExperience(context.Background(), s.Role, fmt.Sprintf("death:%s:%d:%d", s.Run, s.Room.ID, entity), delta, s.Gameplay.Level)
			if e != nil {
				return nil, e
			}
			if s.OnLevelUp != nil && s.Gameplay.Level(total) > s.Gameplay.Level(previousTotal) {
				s.OnLevelUp()
			}
			points, e := s.Store.RemainingSkillPoints(context.Background(), s.Role, s.Gameplay.Level(total), *s.Gameplay)
			if e != nil {
				return nil, e
			}
			xpPacket = gamewire.ExperiencePoints(s.Gameplay.Level(total), total, points)
		}
	}
	packets := []Packet{{"tutorial_death_ack", 1, 39, []byte{1}}, {"tutorial_scene_entity_retired", 0, 38, body}}
	if xpPacket != nil {
		packets = append(packets, Packet{"monster_experience", 0, 37, xpPacket})
	}
	return packets, nil
}
