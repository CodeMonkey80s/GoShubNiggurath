package game

import (
	"fmt"
	"log/slog"
	"math/rand"
	"path/filepath"
	"time"

	"github.com/veandco/go-sdl2/mix"
	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

// defaultSoundAssetDir is the fallback directory holding the generated WAV
// sound effects and ambient music loops when the config does not set
// asset_sounds_path.
const defaultSoundAssetDir = "world/assets/sounds"

// soundAssetDir returns the configured sound asset directory, falling back to
// defaultSoundAssetDir when it is unset.
func soundAssetDir(cfg *config.Config) string {
	if cfg != nil && cfg.AssetSoundsPath != "" {
		return cfg.AssetSoundsPath
	}
	return defaultSoundAssetDir
}

// soundCue identifies one logical sound effect with one or more variants.
type soundCue int

const (
	soundCuePlayerMove soundCue = iota
	soundCueMonsterMove
	soundCueBump
	soundCueAttack
	soundCueHurt
	soundCueEnemyDeath
	soundCuePlayerStun
	soundCuePlayerDeath
	soundCueConsumeCorpse
	soundCueConsumePile
	soundCuePodSmashEmpty
	soundCuePodSmashCharged
	soundCuePodCharge
	soundCuePodSpawn
	soundCueTerminalHit
	soundCueTerminalDestroy
	soundCueAbilityMutate
	soundCueAbilityStomp
	soundCueAbilityTeleport
	soundCueAbilityBleat
	soundCueAbilityFrenzy
	soundCueAbilityRegenerate
	soundCueAbilityDenied
	soundCueStunnedTurnSkip
	soundCueCausticFire
	soundCueIvyCharge
	soundCueIvyFireBlue
	soundCueIvyFireRed
	soundCueMonsterTeleport
	soundCueEnemyStun
	soundCueEnemyConfuse
	soundCueEnemyAlert
	soundCueEnemyLostTarget
	soundCueAcidPlace
	soundCueAcidBurn
	soundCueProjectileHitWall
	soundCueTravel
	soundCueWin
	soundCueTitleStart
	soundCueUIOpen
	soundCueUIClose
	soundCueWait
	soundCueCount
)

// soundFiles lists the WAV variants loaded for each cue.
var soundFiles = [soundCueCount][]string{
	soundCuePlayerMove:        {"player_move_1.wav", "player_move_2.wav", "player_move_3.wav", "player_move_4.wav"},
	soundCueMonsterMove:       {"monster_move_1.wav", "monster_move_2.wav", "monster_move_3.wav", "monster_move_4.wav"},
	soundCueBump:              {"bump_1.wav", "bump_2.wav", "bump_3.wav"},
	soundCueAttack:            {"attack_1.wav", "attack_2.wav", "attack_3.wav"},
	soundCueHurt:              {"hurt_1.wav", "hurt_2.wav", "hurt_3.wav"},
	soundCueEnemyDeath:        {"enemy_death_1.wav", "enemy_death_2.wav", "enemy_death_3.wav"},
	soundCuePlayerStun:        {"player_stun_1.wav"},
	soundCuePlayerDeath:       {"player_death_1.wav"},
	soundCueConsumeCorpse:     {"consume_corpse_1.wav", "consume_corpse_2.wav"},
	soundCueConsumePile:       {"consume_pile_1.wav"},
	soundCuePodSmashEmpty:     {"pod_smash_empty_1.wav", "pod_smash_empty_2.wav"},
	soundCuePodSmashCharged:   {"pod_smash_charged_1.wav", "pod_smash_charged_2.wav"},
	soundCuePodCharge:         {"pod_charge_1.wav"},
	soundCuePodSpawn:          {"pod_spawn_1.wav", "pod_spawn_2.wav"},
	soundCueTerminalHit:       {"terminal_hit_1.wav", "terminal_hit_2.wav"},
	soundCueTerminalDestroy:   {"terminal_destroy_1.wav"},
	soundCueAbilityMutate:     {"mutate_1.wav"},
	soundCueAbilityStomp:      {"stomp_1.wav"},
	soundCueAbilityTeleport:   {"teleport_1.wav"},
	soundCueAbilityBleat:      {"bleat_1.wav"},
	soundCueAbilityFrenzy:     {"frenzy_1.wav"},
	soundCueAbilityRegenerate: {"regenerate_1.wav"},
	soundCueAbilityDenied:     {"ability_denied_1.wav"},
	soundCueStunnedTurnSkip:   {"stunned_turn_skip_1.wav"},
	soundCueCausticFire:       {"caustic_fire_1.wav", "caustic_fire_2.wav"},
	soundCueIvyCharge:         {"ivy_charge_1.wav"},
	soundCueIvyFireBlue:       {"ivy_fire_blue_1.wav", "ivy_fire_blue_2.wav"},
	soundCueIvyFireRed:        {"ivy_fire_red_1.wav", "ivy_fire_red_2.wav"},
	soundCueMonsterTeleport:   {"monster_teleport_1.wav"},
	soundCueEnemyStun:         {"enemy_stun_1.wav"},
	soundCueEnemyConfuse:      {"enemy_confuse_1.wav"},
	soundCueEnemyAlert:        {"enemy_alert_1.wav"},
	soundCueEnemyLostTarget:   {"enemy_lost_target_1.wav"},
	soundCueAcidPlace:         {"acid_place_1.wav", "acid_place_2.wav"},
	soundCueAcidBurn:          {"acid_burn_1.wav", "acid_burn_2.wav"},
	soundCueProjectileHitWall: {"projectile_hit_wall_1.wav"},
	soundCueTravel:            {"travel_1.wav"},
	soundCueWin:               {"win_1.wav"},
	soundCueTitleStart:        {"title_start_1.wav"},
	soundCueUIOpen:            {"ui_open_1.wav"},
	soundCueUIClose:           {"ui_close_1.wav"},
	soundCueWait:              {"wait_1.wav"},
}

// musicCue identifies a looping ambient music track.
type musicCue int

const (
	musicCueTitle musicCue = iota
	musicCueDeath
	musicCueWin
	musicCueCount
)

var musicFiles = [musicCueCount]string{
	musicCueTitle: "music_title.wav",
	musicCueDeath: "music_death.wav",
	musicCueWin:   "music_win.wav",
}

// soundPlayer is the minimal audio interface used by game events. A nil or
// disabled player makes play a no-op.
type soundPlayer interface {
	play(cue soundCue) error
	playMusic(cue musicCue) error
	stopMusic()
	setMuted(muted bool) error
	close()
}

// mixAudio owns SDL_mixer chunks and music loaded from disk.
type mixAudio struct {
	logger *slog.Logger
	chunks [soundCueCount][]*mix.Chunk
	music  [musicCueCount]*mix.Music
	rng    *rand.Rand

	currentMusic musicCue
	musicPlaying bool
	musicWanted  bool
	muted        bool
	closed       bool
}

// newMixAudio initializes SDL_mixer and loads every sound variant and music
// track from dir. When no audio device is available the game logs a warning
// and continues silently, returning a nil player and nil error.
func newMixAudio(logger *slog.Logger, dir string) (*mixAudio, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if err := sdl.Init(sdl.INIT_AUDIO); err != nil {
		logger.Warn("initializing SDL audio subsystem", "error", err)
		return nil, nil
	}
	if err := mix.Init(0); err != nil {
		sdl.QuitSubSystem(sdl.INIT_AUDIO)
		logger.Warn("initializing SDL_mixer", "error", err)
		return nil, nil
	}
	if err := mix.OpenAudio(mix.DEFAULT_FREQUENCY, mix.DEFAULT_FORMAT, mix.DEFAULT_CHANNELS, 1024); err != nil {
		mix.Quit()
		sdl.QuitSubSystem(sdl.INIT_AUDIO)
		logger.Warn("opening audio device", "error", err)
		return nil, nil
	}
	mix.AllocateChannels(16)
	mix.VolumeMusic(64)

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
	for cue, name := range musicFiles {
		path := filepath.Join(dir, name)
		music, err := mix.LoadMUS(path)
		if err != nil {
			a.close()
			return nil, fmt.Errorf("loading music %q: %w", path, err)
		}
		a.music[cue] = music
	}
	return a, nil
}

// play chooses a random variant for cue and starts it on the first free mixer
// channel.
func (a *mixAudio) play(cue soundCue) error {
	if a == nil || a.muted || cue < 0 || cue >= soundCueCount {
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

// playMusic starts the requested looping track, leaving it playing if it is
// already the active track. While muted the track is remembered so it can
// start on unmute.
func (a *mixAudio) playMusic(cue musicCue) error {
	if a == nil || cue < 0 || cue >= musicCueCount {
		return nil
	}
	if a.musicWanted && a.currentMusic == cue && (a.muted || a.musicPlaying) {
		return nil
	}
	a.currentMusic = cue
	a.musicWanted = true
	if a.muted {
		return nil
	}
	mix.HaltMusic()
	a.musicPlaying = false
	music := a.music[cue]
	if music == nil {
		return nil
	}
	if err := music.Play(-1); err != nil {
		return fmt.Errorf("playing music cue %d: %w", cue, err)
	}
	a.musicPlaying = true
	return nil
}

// stopMusic halts the currently playing music track and clears the track that
// would resume after unmuting.
func (a *mixAudio) stopMusic() {
	if a == nil {
		return
	}
	mix.HaltMusic()
	a.musicPlaying = false
	a.musicWanted = false
}

// setMuted enables or disables audio output. Muting halts active sound effects
// and music; unmuting resumes the track that was active before muting.
func (a *mixAudio) setMuted(muted bool) error {
	if a == nil || a.muted == muted {
		return nil
	}
	a.muted = muted
	if muted {
		mix.HaltChannel(-1)
		mix.HaltMusic()
		a.musicPlaying = false
		return nil
	}
	if a.musicWanted {
		return a.playMusic(a.currentMusic)
	}
	return nil
}

// close frees loaded chunks and music and shuts down SDL_mixer and the SDL
// audio subsystem. It is safe to call multiple times.
func (a *mixAudio) close() {
	if a == nil || a.closed {
		return
	}
	a.closed = true
	a.stopMusic()
	for cue := range a.music {
		if a.music[cue] != nil {
			a.music[cue].Free()
			a.music[cue] = nil
		}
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
	sdl.QuitSubSystem(sdl.INIT_AUDIO)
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

// playMusic starts the given music track when audio is enabled and initialized.
func (g *Game) playMusic(cue musicCue) {
	if g == nil || g.audio == nil {
		return
	}
	if err := g.audio.playMusic(cue); err != nil {
		g.loggerOrDefault().Debug("playing music", "cue", cue, "error", err)
	}
}

// stopMusic halts any currently playing music when audio is initialized.
func (g *Game) stopMusic() {
	if g == nil || g.audio == nil {
		return
	}
	g.audio.stopMusic()
}

// toggleSound flips muted state and applies it to the audio player. It does
// not advance the game turn.
func (g *Game) toggleSound() {
	if g == nil {
		return
	}
	g.soundMuted = !g.soundMuted
	if g.audio == nil {
		return
	}
	if err := g.audio.setMuted(g.soundMuted); err != nil {
		g.loggerOrDefault().Debug("toggling sound", "muted", g.soundMuted, "error", err)
	}
}
