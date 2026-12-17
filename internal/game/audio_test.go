package game

import (
	"os"
	"path/filepath"
	"testing"

	"lab47v1/internal/config"
)

type recordingAudio struct {
	cues []soundCue
}

func (r *recordingAudio) play(cue soundCue) error {
	r.cues = append(r.cues, cue)
	return nil
}

func (r *recordingAudio) close() {}

func newAudioTestGame(t *testing.T, audio soundPlayer) *Game {
	t.Helper()
	return &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, HP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		monsterPos: make(map[pos]*monster),
		audio:      audio,
	}
}

func TestSoundAssetsPresent(t *testing.T) {
	dir := filepath.Join("..", "..", soundAssetDir)
	for cue, files := range soundFiles {
		if len(files) == 0 {
			t.Errorf("sound cue %d has no variants", cue)
		}
		for _, name := range files {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Errorf("reading sound %q: %v", name, err)
				continue
			}
			if len(data) < 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
				t.Errorf("sound %q is not a RIFF/WAVE file", name)
			}
		}
	}
}

func TestSoundCueWiring(t *testing.T) {
	t.Run("player move", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		g.movePlayer(1, 0)
		wantSingleCue(t, audio, soundCuePlayerMove)
	})

	t.Run("player bump", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		g.player.X = 1
		g.movePlayer(-1, 0)
		wantSingleCue(t, audio, soundCueBump)
	})

	t.Run("attack monster", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		m := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 0}, 3, 1)
		g.movePlayer(1, 0)
		if m.dead {
			t.Fatal("monster died from one hit")
		}
		wantSingleCue(t, audio, soundCueAttack)
	})

	t.Run("player takes damage", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		g.attackPlayer()
		wantSingleCue(t, audio, soundCueHurt)
	})

	t.Run("monster move", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		m := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 1, Speed: 100}, 3, 1)
		g.moveMonsterTo(m, pos{x: 3, y: 1})
		wantSingleCue(t, audio, soundCueMonsterMove)
	})
}

func wantSingleCue(t *testing.T, audio *recordingAudio, want soundCue) {
	t.Helper()
	if len(audio.cues) != 1 || audio.cues[0] != want {
		t.Fatalf("played cues = %v, want [%d]", audio.cues, want)
	}
}
