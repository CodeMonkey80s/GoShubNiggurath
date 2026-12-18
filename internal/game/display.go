package game

import (
	"fmt"
	"log/slog"

	"github.com/veandco/go-sdl2/img"
	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

// display owns the SDL window, renderer, fonts and optional CRT overlay.
type display struct {
	window            *sdl.Window
	renderer          *sdl.Renderer
	font              *Font
	indicatorFont     *Font
	overlay           *sdl.Texture
	lowHealthVignette *sdl.Texture
	scale             int32

	// mapLayer caches the static map tiles in a texture. It is rebuilt when
	// mapLayerDirty is set (on map change or a tile mutation).
	mapLayer      *sdl.Texture
	mapLayerDirty bool

	sdlReady bool
	imgReady bool
}

// init initializes SDL and creates the window, renderer, fonts and optional
// CRT overlay. It closes partially created resources on failure.
func (d *display) init(cfg *config.Config, logger *slog.Logger) error {
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return fmt.Errorf("initializing SDL: %w", err)
	}
	d.sdlReady = true

	if err := img.Init(img.INIT_PNG); err != nil {
		d.Close()
		return fmt.Errorf("initializing SDL_image: %w", err)
	}
	d.imgReady = true

	// Keep the integer/fractional upscale of the logical surface crisp.
	sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, "nearest")

	windowFlags := uint32(sdl.WINDOW_SHOWN)
	if cfg.Fullscreen {
		windowFlags = sdl.WINDOW_FULLSCREEN_DESKTOP
	}

	var err error
	d.window, err = sdl.CreateWindow(
		"github.com/CodeMonkey80s/GoShubNiggurath",
		sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED,
		cfg.ResolutionWidth, cfg.ResolutionHeight,
		windowFlags,
	)
	if err != nil {
		d.Close()
		return fmt.Errorf("creating window: %w", err)
	}

	// Hide the OS cursor for the whole session; Close restores it.
	if _, err := sdl.ShowCursor(sdl.DISABLE); err != nil {
		d.Close()
		return fmt.Errorf("hiding cursor: %w", err)
	}

	d.renderer, err = sdl.CreateRenderer(d.window, -1, sdl.RENDERER_ACCELERATED)
	if err != nil {
		d.Close()
		return fmt.Errorf("creating renderer: %w", err)
	}

	// Render in the configured resolution; SDL scales the logical surface to
	// the actual window (the desktop resolution when fullscreen).
	if err := d.renderer.SetLogicalSize(cfg.ResolutionWidth, cfg.ResolutionHeight); err != nil {
		d.Close()
		return fmt.Errorf("setting logical size: %w", err)
	}

	d.scale = computeScale(cfg)

	d.font, err = loadFont(d.renderer, cfg.AssetBitmapFontPath, d.scale)
	if err != nil {
		d.Close()
		return err
	}

	indicatorScale := indicatorFontScale(d.scale, cfg.IndicatorSize)
	d.indicatorFont, err = loadFont(d.renderer, cfg.AssetBitmapFontPath, indicatorScale)
	if err != nil {
		d.Close()
		return err
	}

	if cfg.Scanlines {
		tint, err := scanlineColor(cfg)
		if err != nil {
			d.Close()
			return err
		}
		winWidth, winHeight := d.window.GetSize()
		d.overlay, err = createGlassOverlay(d.renderer, winWidth, winHeight, tint, cfg.ScanlinesVignette)
		if err != nil {
			d.Close()
			return err
		}
	}

	if cfg.LowHealthVignette {
		d.lowHealthVignette, err = createLowHealthVignette(
			d.renderer, cfg.ResolutionWidth, cfg.ResolutionHeight,
			colorLowHealthVignette, lowHealthVignetteMaxAlpha,
		)
		if err != nil {
			d.Close()
			return err
		}
	}

	width, height := d.window.GetSize()
	logger.Info("window created",
		"width",
		width,
		"height",
		height,
		"fullscreen",
		cfg.Fullscreen,
		"scale",
		d.scale,
		"scanlines",
		cfg.Scanlines,
	)

	return nil
}

// computeScale derives the integer pixel scale that maps one 8x8 glyph into
// the configured resolution (e.g. 1920 / (48*8) = 5, i.e. 40x40 tiles).
func computeScale(cfg *config.Config) int32 {
	scaleX := cfg.ResolutionWidth / (viewportCols * glyphWidth)
	scaleY := cfg.ResolutionHeight / (viewportRows * glyphHeight)
	scale := max(min(scaleY, scaleX), 1)
	return scale
}

// Close releases SDL resources in reverse order of creation. It is safe to
// call multiple times.
func (d *display) Close() {
	if d.mapLayer != nil {
		_ = d.mapLayer.Destroy()
		d.mapLayer = nil
	}
	if d.overlay != nil {
		_ = d.overlay.Destroy()
		d.overlay = nil
	}
	if d.lowHealthVignette != nil {
		_ = d.lowHealthVignette.Destroy()
		d.lowHealthVignette = nil
	}
	if d.indicatorFont != nil {
		d.indicatorFont.Destroy()
		d.indicatorFont = nil
	}
	if d.font != nil {
		d.font.Destroy()
		d.font = nil
	}
	if d.renderer != nil {
		_ = d.renderer.Destroy()
		d.renderer = nil
	}
	if d.window != nil {
		_ = d.window.Destroy()
		d.window = nil
	}
	if d.imgReady {
		img.Quit()
		d.imgReady = false
	}
	if d.sdlReady {
		// Restore the cursor so the desktop is usable after the game exits.
		_, _ = sdl.ShowCursor(sdl.ENABLE)
		sdl.Quit()
		d.sdlReady = false
	}
}
