package glrender

import (
	"os"
	"sync/atomic"
)

// Cached environment flags for the paint hot path. Reading the process
// environment (syscall.Getenv) on every DrawText / scissor sync / glyph
// layout was measured at ~10% of CPU. Flags are read once at startup;
// tests that toggle them must use the setEnvForTest helpers below or
// set the variable before process start. Behaviour is otherwise
// identical: an unset flag is false/empty exactly as os.Getenv.

// envFlag is a once-read boolean environment flag.
type envFlag struct {
	name string
	set  atomic.Bool
	done atomic.Bool
}

func (f *envFlag) get() bool {
	if !f.done.Load() {
		f.set.Store(os.Getenv(f.name) == "1")
		f.done.Store(true)
	}
	return f.set.Load()
}

// envSet is a once-read non-empty environment variable.
type envSet struct {
	name string
	val  atomic.Value // string
	done atomic.Bool
}

func (f *envSet) get() string {
	if !f.done.Load() {
		f.val.Store(os.Getenv(f.name))
		f.done.Store(true)
	}
	if v := f.val.Load(); v != nil {
		return v.(string)
	}
	return os.Getenv(f.name)
}

func (f *envSet) isSet() bool { return f.get() != "" }

// Hot-path flags (per-glyph / per-vertex / per-DrawText).
var (
	envSkipSDF       = envFlag{name: "MEUI_SKIP_SDF"}
	envSkipTri       = envFlag{name: "MEUI_SKIP_TRI"}
	envSkipText      = envFlag{name: "MEUI_SKIP_TEXT"}
	envTextLCD       = envFlag{name: "MEUI_TEXT_LCD"}
	envNoClip        = envSet{name: "MEUI_NO_CLIP"}
	envNoPathCache   = envSet{name: "MEUI_NO_PATHCACHE"}
	envScissorTrace  = envSet{name: "MEUI_SCISSOR_TRACE"}
	envLayoutDebug   = envSet{name: "MEUI_LAYOUT_DEBUG"}
	envFlushDebug    = envSet{name: "MEUI_FLUSH_DEBUG"}
	envPrimDebug     = envSet{name: "MEUI_PRIM_DEBUG"}
	envDebugText     = envSet{name: "MEUI_DEBUG_TEXT"}
	envBtnDebug      = envSet{name: "MEUI_BTN_DEBUG"}
	envClipDebug     = envSet{name: "MEUI_CLIP_DEBUG"}
	envCanvasMatrix  = envSet{name: "MEUI_CANVAS_MATRIX_TRACE"}
	envTextHinting0  = envSet{name: "MEUI_TEXT_HINTING"}
	envGradientDebug = envSet{name: "MEUI_GRADIENT_DEBUG"}
	envClearCaller   = envSet{name: "MEUI_CLEAR_CALLER"}
	envClearTrace    = envSet{name: "MEUI_CLEAR_TRACE"}
)

// textHintingOff reports MEUI_TEXT_HINTING=="0" (cached once).
func textHintingOff() bool { return envTextHinting0.get() == "0" }
