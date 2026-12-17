package game

import (
	"fmt"
	"log/slog"
	"math/rand"
	"path/filepath"
	"time"

	"github.com/veandco/go-sdl2/mix"
	"github.com/veandco/go-sdl2/sdl"
)

// soundAssetDir is the directory holding the generated WAV sound effects.
const soundAssetDir = "world/assets/sounds"

// soundCue identifies one logical sound effect with one or more variants.
type soundCue int

const (
	soundCuePlayerMove soundCue = iota
	soundCueMonsterMove
	soundCueBump
	soundCueAttack
	soundCueHurt
	soundCueCount
)

// soundFiles lists the WAV variants loaded for each cue.
var soundFiles = [soundCueCount][]string{
	soundCuePlayerMove:  {"player_move_1.wav", "player_move_2.wav", "player_move_3.wav", "player_move_4.wav"},
	soundCueMonsterMove: {"monster_move_1.wav", "monster_move_2.wav", "monster_move_3.wav", "monster_move_4.wav"},
	soundCueBump:        {"bump_1.wav", "bump_2.wav", "bump_3.wav"},
	soundCueAttack:      {"attack_1.wav", "attack_2.wav", "attack_3.wav"},
	soundCueHurt:        {"hurt_1.wav", "hurt_2.wav", "hurt_3.wav"},
}

// soundPlayer is the minimal audio interface used by game events. A nil or
// disabled player makes play a no-op.
type soundPlayer interface {
	play(cue soundCue) error
	close()
}

// mixAudio owns SDL_mixer chunks loaded from disk.
type mixAudio struct {
	logger *slog.Logger
	chunks [soundCueCount][]*mix.Chunk
	rng    *rand.Rand
}

// newMixAudio initializes SDL_mixer and loads every sound variant from dir.
// When no audio device is available the game logs a warning and continues
// silently, returning a nil player and nil error.
func newMixAudio(logger *slog.Logger, dir string) (*mixAudio, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if err := sdl.Init(sdl.INIT_AUDIO); err != nil {
		logger.Warn("initializing SDL audio subsystem", "error", err)
		return nil, nil
	}
	if err := mix.Init(0); err != nil {
		logger.Warn("initializing SDL_mixer", "error", err)
		return nil, nil
	}
	if err := mix.OpenAudio(mix.DEFAULT_FREQUENCY, mix.DEFAULT_FORMAT, mix.DEFAULT_CHANNELS, 1024); err != nil {
		mix.Quit()
		logger.Warn("opening audio device", "error", err)
		return nil, nil
	}
	mix.AllocateChannels(16)

	a := &mixAudio{
		logger: logger,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	for cue, files := range soundFiles {
		chunks := make([]*mix.Chunk, 0, len(files))
		for _, name := range files {
			path := filepath.Join(dir, name)
			chunk, err := mix.LoadWAV(path)
			if err != nil {
				a.close()
				return nil, fmt.Errorf("loading sound %q: %w", path, err)
			}
			chunks = append(chunks, chunk)
		}
		a.chunks[cue] = chunks
	}
	return a, nil
}

// play chooses a random variant for cue and starts it on the first free mixer
// channel.
func (a *mixAudio) play(cue soundCue) error {
	if a == nil || cue < 0 || cue >= soundCueCount {
		return nil
	}
	choices := a.chunks[cue]
	if len(choices) == 0 {
		return nil
	}
	idx := 0
	if a.rng != nil && len(choices) > 1 {
		idx = a.rng.Intn(len(choices))
	}
	if _, err := choices[idx].Play(-1, 0); err != nil {
		return fmt.Errorf("playing sound cue %d: %w", cue, err)
	}
	return nil
}

// close frees loaded chunks and shuts down SDL_mixer.
func (a *mixAudio) close() {
	if a == nil {
		return
	}
	for cue := range a.chunks {
		for _, chunk := range a.chunks[cue] {
			if chunk != nil {
				chunk.Free()
			}
		}
		a.chunks[cue] = nil
	}
	mix.CloseAudio()
	mix.Quit()
}

// playSound plays the given cue when audio is enabled and initialized.
func (g *Game) playSound(cue soundCue) {
	if g == nil || g.audio == nil {
		return
	}
	if err := g.audio.play(cue); err != nil {
		g.loggerOrDefault().Debug("playing sound", "cue", cue, "error", err)
	}
}
