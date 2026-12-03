#version 330 core
struct Uniforms {
    vec2 pos;
    vec2 size;
    vec2 screenSize;
    float angle;
    float _pad;
};
struct VsIn {
    vec2 pos;
};
struct VsOut {
    vec4 position;
    vec2 local;
};
layout(std140) uniform Uniforms_block_0Vertex { Uniforms _group_1_binding_0_vs; };

layout(location = 0) in vec2 _p2vs_location0;
smooth out vec2 _vs2fs_location0;

void main() {
    VsIn in_ = VsIn(_p2vs_location0);
    VsOut out_ = VsOut(vec4(0.0), vec2(0.0));
    vec2 _e5 = _group_1_binding_0_vs.size;
    vec2 p = (in_.pos * _e5);
    float _e9 = _group_1_binding_0_vs.angle;
    float c = cos(_e9);
    float _e13 = _group_1_binding_0_vs.angle;
    float s = sin(_e13);
    vec2 rotated = vec2(((p.x * c) - (p.y * s)), ((p.x * s) + (p.y * c)));
    out_.local = in_.pos;
    vec2 _e30 = _group_1_binding_0_vs.pos;
    vec2 finalPos = (_e30 + rotated);
    vec2 _e34 = _group_1_binding_0_vs.screenSize;
    vec2 ndc = (finalPos / _e34);
    out_.position = vec4(((ndc.x * 2.0) - 1.0), (1.0 - (ndc.y * 2.0)), 0.0, 1.0);
    VsOut _e50 = out_;
    gl_Position = _e50.position;
    _vs2fs_location0 = _e50.local;
    return;
}

