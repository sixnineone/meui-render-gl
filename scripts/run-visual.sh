#!/bin/sh
# Run each GL draw test in its own process (one window/context per
# process — SDL Quit/re-init cycles between tests corrupt GL state;
# see claimDrawTestSlot in zz_generated_draw_test.go).
set -e
export DISPLAY=${DISPLAY:-:99}
export MEUI_GL_TESTS=1
export MEUI_GL_REQUIRE=1
for t in \
  TestGeneratedGLSLDraws \
  TestDrawColorUsesGeneratedGLSL \
  TestDrawTrianglesUsesGeneratedGLSL \
  TestDrawGlyphsUsesGeneratedGLSL \
  TestSDFUsesGeneratedGLSL \
  TestSDFImageUsesGeneratedGLSL \
  TestOffscreenPassSeparatesItsState \
; do
  echo "== $t"
  go test -tags visual . -count=1 -timeout 300s -run "^${t}$"
done
echo "run-visual: all passed"
