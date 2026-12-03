# meui-render-gl

OpenGL/OpenGL ES renderer for MeUI, extracted from `mobilegles`.

The package is `glrender`. It contains the canvas, glyph atlas, SDF batch,
offscreen renderer and GL state cache. Window/input code lives in `meui-sdl`;
the public adapter remains `meui-gl`.

`mobilegles` v0.2.1 remains published as the compatibility module for older
imports; new code should use this module.
