# meui-render-gl

OpenGL/OpenGL ES renderer for MeUI. Package `glrender`.

This module contains the canvas, glyph atlas, SDF batch, offscreen renderer and
GL state cache. Window/input code lives in `meui-sdl`; the public application
adapter is `meui-gl`. Core never imports this package.

## Production paths

On a GL 3.3+ context every major batch uses generated GLSL from
`meui-shaders`:

| Path | Generated shader |
|---|---|
| solid color / rect batch | `rect.vert/frag` |
| triangle batch | `tri.vert/frag` |
| glyph text | `text.vert/frag` |
| SDF shapes and images | `sdf8.vert/frag` (eight 2D atlas samplers) |

`CompileGeneratedGLSL` compiles and links the embedded artifacts. Older GL 2.1 /
GLES 2.0 contexts keep the legacy GLSL 120/ES 100 fallback.

The generated programs use the resource layout the renderer actually binds:
vertex textures set 0, vertex uniforms set 1, fragment textures/samplers set 2,
fragment uniforms set 3.

## Tests

```sh
go test ./...
MEUI_GL_TESTS=1 go test ./...   # needs a display + GL 3.3, opt-in
```

Linux/X11 GL integration tests draw and read back generated rect, triangle,
text and SDF output. They are opt-in because the GL context is process-global.

macOS hosted CI fails before shader dispatch with
`GL functions not loaded: no current GL context`; SDL creates a window/context,
but the hosted runner never makes it current. Windows hosted CI also fails to
obtain a usable GL 3.3 context (including with Mesa llvmpipe). See
`docs/performance.md` and the runtime notes for the evidence.

## Compatibility

`mobilegles` remains published for old imports but is no longer in the current
stack. New code should use:

```text
meui-render-gl  GL renderer
meui-sdl        window/input
meui-gl         application-facing SDL3 + GL adapter
```

MIT.
