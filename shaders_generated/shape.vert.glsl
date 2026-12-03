#version 330 core
struct Uniforms {
    vec2 screenSize;
    float clipEnabled;
    float _pad;
};
struct VsIn {
    vec2 center;
    vec2 local;
    vec2 half_;
    float angle;
    vec4 color;
    float shapeType;
    vec2 clipMin;
    vec2 clipMax;
};
struct VsOut {
    vec4 position;
    vec2 local;
    vec4 color;
    float shapeType;
    vec2 clipMin;
    vec2 clipMax;
    vec2 fragPos;
};
layout(std140) uniform Uniforms_block_0Vertex { Uniforms _group_1_binding_0_vs; };

layout(location = 0) in vec2 _p2vs_location0;
layout(location = 1) in vec2 _p2vs_location1;
layout(location = 2) in vec2 _p2vs_location2;
layout(location = 3) in float _p2vs_location3;
layout(location = 4) in vec4 _p2vs_location4;
layout(location = 5) in float _p2vs_location5;
layout(location = 6) in vec2 _p2vs_location6;
layout(location = 7) in vec2 _p2vs_location7;
smooth out vec2 _vs2fs_location0;
smooth out vec4 _vs2fs_location1;
smooth out float _vs2fs_location2;
smooth out vec2 _vs2fs_location3;
smooth out vec2 _vs2fs_location4;
smooth out vec2 _vs2fs_location5;

void main() {
    VsIn in_ = VsIn(_p2vs_location0, _p2vs_location1, _p2vs_location2, _p2vs_location3, _p2vs_location4, _p2vs_location5, _p2vs_location6, _p2vs_location7);
    VsOut out_ = VsOut(vec4(0.0), vec2(0.0), vec4(0.0), 0.0, vec2(0.0), vec2(0.0), vec2(0.0));
    out_.local = in_.local;
    out_.color = in_.color;
    out_.shapeType = in_.shapeType;
    out_.clipMin = in_.clipMin;
    out_.clipMax = in_.clipMax;
    float c = cos(in_.angle);
    float s = sin(in_.angle);
    vec2 off = ((in_.local * 2.0) * in_.half_);
    vec2 world = (in_.center + vec2(((c * off.x) - (s * off.y)), ((s * off.x) + (c * off.y))));
    float _e39 = _group_1_binding_0_vs.screenSize.y;
    out_.fragPos = vec2(world.x, (_e39 - world.y));
    vec2 _e45 = _group_1_binding_0_vs.screenSize;
    vec2 ndc = (world / _e45);
    out_.position = vec4(((ndc.x * 2.0) - 1.0), (1.0 - (ndc.y * 2.0)), 0.0, 1.0);
    VsOut _e61 = out_;
    gl_Position = _e61.position;
    _vs2fs_location0 = _e61.local;
    _vs2fs_location1 = _e61.color;
    _vs2fs_location2 = _e61.shapeType;
    _vs2fs_location3 = _e61.clipMin;
    _vs2fs_location4 = _e61.clipMax;
    _vs2fs_location5 = _e61.fragPos;
    return;
}

