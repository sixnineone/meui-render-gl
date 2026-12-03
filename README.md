# meui-render-gl

OpenGL/OpenGL ES renderer for MeUI, extracted from `mobilegles`.

The package is `glrender`. It contains the canvas, glyph atlas, SDF batch,
offscreen renderer and GL state cache. Window/input code lives in `meui-sdl`;
the public adapter remains `meui-gl`.

`mobilegles` v0.2.1 remains published as the compatibility module for older
imports; new code should use this module.

## Generated GLSL

`shaders_generated/` embeds the GLSL 330 artifacts from `meui-shaders`.
`CompileGeneratedGLSL` compiles and links them, and the test suite draws a
generated rect program with UBOs and verifies the pixel under a GL 3.3
compatibility context.

The production renderer still uses the legacy GLSL 120/ES 100 programs; the
generated path is the migration target.

When the context is GL 3.3+, `DrawColor` automatically uses the generated GLSL
rect program with UBOs. The rest of the canvas still uses the legacy programs.

On GL 3.3+, the triangle batch also uses the generated `tri.vert/frag` shaders;
`TestDrawTrianglesUsesGeneratedGLSL` verifies the pixel readback.

On GL 3.3+, glyph batches use the generated `text.vert/frag` program; image
quads stay in the SDF stream. Opt-in GL integration tests run with
`MEUI_GL_TESTS=1 go test ./...`.

On GL 3.3+, the SDF/image stream uses the generated `sdf8` fragment variant that
keeps the eight 2D atlas samplers. All major production batches now have
generated shader paths.
