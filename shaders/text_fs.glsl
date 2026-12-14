#version 120
uniform sampler2D uTexture;
uniform int uIsImage;
// Colour filter (RENDER-3): 4x5 matrix in straight-alpha space.
// Rows: R,G,B,A coefficient rows + offset column packed into the
// translation components (index 4, 9, 14, 19 in core layout).
uniform float uHasMatrix;
uniform vec4 uColorMatrix0;
uniform vec4 uColorMatrix1;
uniform vec4 uColorMatrix2;
uniform vec4 uColorMatrix3;
uniform vec4 uColorMatrixOff;
varying vec2 vUv;
varying vec4 vColor;
varying vec2 vClipMin;
varying vec2 vClipMax;
varying vec2 vFragPos; // from the geometry, not gl_FragCoord (which lags a resize)
uniform float uClipEnabled;
void main() {
  // Per-vertex clip (GL window coords): batches span clip changes.
  if (uClipEnabled > 0.5 &&
      (vFragPos.x < vClipMin.x || vFragPos.x >= vClipMax.x ||
       vFragPos.y < vClipMin.y || vFragPos.y >= vClipMax.y)) {
    discard;
  }
  vec4 t = texture2D(uTexture, vUv);
  if (uIsImage == 0) {
    // Glyph atlas stores per-channel coverage: LCD subpixel masks
    // (R/G/B differ) or replicated grayscale. Output PREMULTIPLIED
    // per channel; blend (ONE, ONE_MINUS_SRC_COLOR) composites each
    // subpixel separately. Framebuffer alpha uses the average coverage
    // so the window compositor sees a sane opacity.
    vec3 m = t.rgb;
    float a = (m.r + m.g + m.b) / 3.0 * vColor.a;
    gl_FragColor = vec4(vColor.rgb * m * vColor.a, a);
  } else {
    // Image textures are premultiplied; scaling by vColor keeps them so.
    vec4 col = t * vColor;
    if (uHasMatrix > 0.5) {
      // Colour filter in straight space, then re-premultiply.
      float aInv = col.a > 0.001 ? 1.0 / col.a : 0.0;
      vec4 straight = vec4(col.rgb * aInv, col.a);
      vec4 f = vec4(
        dot(uColorMatrix0, straight) + uColorMatrixOff.x,
        dot(uColorMatrix1, straight) + uColorMatrixOff.y,
        dot(uColorMatrix2, straight) + uColorMatrixOff.z,
        dot(uColorMatrix3, straight) + uColorMatrixOff.w);
      f = clamp(f, 0.0, 1.0);
      col = vec4(f.rgb * f.a, f.a);
    }
    gl_FragColor = col;
  }
}
