#version 330 core
struct VsOut {
    vec4 position;
    vec2 uv;
};
smooth out vec2 _vs2fs_location0;

void main() {
    uint idx = uint(gl_VertexID);
    VsOut out_ = VsOut(vec4(0.0), vec2(0.0));
    float x = float(((idx << 1u) & 2u));
    float y = float((idx & 2u));
    out_.uv = vec2(x, y);
    out_.position = vec4(((x * 2.0) - 1.0), (1.0 - (y * 2.0)), 0.0, 1.0);
    VsOut _e24 = out_;
    gl_Position = _e24.position;
    _vs2fs_location0 = _e24.uv;
    return;
}

