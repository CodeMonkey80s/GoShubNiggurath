package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

type recordingAudio struct {
	cues      []soundCue
	musicCues []musicCue
	stopped   bool
	muted     bool
}

func (r *recordingAudio) play(cue soundCue) error {
	if r.muted {
		return nil
	}
	r.cues = append(r.cues, cue)
	return nil
}

func (r *recordingAudio) playMusic(cue musicCue) error {
	if r.muted {
		return nil
	}
	r.musicCues = append(r.musicCues, cue)
	return nil
}

func (r *recordingAudio) stopMusic() {
	r.stopped = true
}

func (r *recordingAudio) setMuted(muted bool) error {
	r.muted = muted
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

func TestSoundAssetDirUsesConfigPath(t *testing.T) {
	if got := soundAssetDir(nil); got != defaultSoundAssetDir {
		t.Fatalf("soundAssetDir(nil) = %q, want %q", got, defaultSoundAssetDir)
	}
	if got := soundAssetDir(&config.Config{}); got != defaultSoundAssetDir {
		t.Fatalf("soundAssetDir(empty) = %q, want %q", got, defaultSoundAssetDir)
	}
	cfg := &config.Config{AssetSoundsPath: "/custom/sounds"}
	if got := soundAssetDir(cfg); got != "/custom/sounds" {
		t.Fatalf("soundAssetDir(configured) = %q, want /custom/sounds", got)
	}
}

func TestSoundAssetsPresent(t *testing.T) {
	dir := filepath.Join("..", "..", defaultSoundAssetDir)
	check := func(name string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("reading sound %q: %v", name, err)
			return
		}
		if len(data) < 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
			t.Errorf("sound %q is not a RIFF/WAVE file", name)
		}
	}
	for cue, files := range soundFiles {
		if len(files) == 0 {
			t.Errorf("sound cue %d has no variants", cue)
		}
		for _, name := range files {
			check(name)
		}
	}
	for _, name := range musicFiles {
		check(name)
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
		g.attackPlayer(nil)
		wantSingleCue(t, audio, soundCueHurt)
	})

	t.Run("monster move", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		m := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 1, Speed: 100}, 3, 1)
		g.moveMonsterTo(m, pos{x: 3, y: 1})
		wantSingleCue(t, audio, soundCueMonsterMove)
	})

	t.Run("enemy death", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		m := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 1}, 3, 1)
		g.killMonster(m)
		wantSingleCue(t, audio, soundCueEnemyDeath)
	})

	t.Run("consume corpse", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		g.player.AP = 1
		g.player.MaxAP = 3
		g.corpses = map[pos]int{{x: 2, y: 1}: 1}
		g.consumePlayer()
		wantSingleCue(t, audio, soundCueConsumeCorpse)
	})

	t.Run("player death and music", func(t *testing.T) {
		audio := &recordingAudio{}
		g := newAudioTestGame(t, audio)
		g.killPlayer()
		wantSingleCue(t, audio, soundCuePlayerDeath)
		if len(audio.musicCues) != 1 || audio.musicCues[0] != musicCueDeath {
			t.Fatalf("music cues = %v, want [%d]", audio.musicCues, musicCueDeath)
		}
	})
}

func wantSingleCue(t *testing.T, audio *recordingAudio, want soundCue) {
	t.Helper()
	if len(audio.cues) != 1 || audio.cues[0] != want {
		t.Fatalf("played cues = %v, want [%d]", audio.cues, want)
	}
}

func TestMixAudioCloseIsIdempotent(t *testing.T) {
	a := &mixAudio{closed: true}
	a.close()
	a.close()
	if !a.closed {
		t.Fatal("close cleared the closed flag")
	}
}

func TestMixAudioMutedPlaySuppressed(t *testing.T) {
	a := &mixAudio{muted: true}
	if err := a.play(soundCuePlayerMove); err != nil {
		t.Fatalf("play while muted: %v", err)
	}
	if err := a.playMusic(musicCueTitle); err != nil {
		t.Fatalf("playMusic while muted: %v", err)
	}
	if !a.musicWanted || a.currentMusic != musicCueTitle {
		t.Fatalf("music state = wanted %v cue %d, want true and %d", a.musicWanted, a.currentMusic, musicCueTitle)
	}
}
