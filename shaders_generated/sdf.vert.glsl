#version 330 core
struct Uniforms {
    vec2 screenSize;
    float clipEnabled;
    float _pad;
    vec4 clipPlanes[24];
};
struct VsIn {
    vec2 pos;
    vec2 local;
    vec2 half_;
    float radius;
    float style;
    float strokeW;
    vec4 color;
    vec2 clipMin;
    vec2 clipMax;
    vec2 uv;
    float mode;
    float texUnit;
    float aa;
    vec2 clipRange;
    vec4 gradA;
    vec4 gradB;
};
struct VsOut {
    vec4 position;
    vec4 localHalf;
    vec4 params;
    vec4 color;
    vec4 clipRect;
    vec4 uvUnitAa;
    vec4 clipRangeGradA;
    vec4 grad;
    vec4 fragGradBz;
};
layout(std140) uniform Uniforms_block_0Vertex { Uniforms _group_1_binding_0_vs; };

layout(location = 0) in vec2 _p2vs_location0;
layout(location = 1) in vec2 _p2vs_location1;
layout(location = 2) in vec2 _p2vs_location2;
layout(location = 3) in float _p2vs_location3;
layout(location = 4) in float _p2vs_location4;
layout(location = 5) in float _p2vs_location5;
layout(location = 6) in vec4 _p2vs_location6;
layout(location = 7) in vec2 _p2vs_location7;
layout(location = 8) in vec2 _p2vs_location8;
layout(location = 9) in vec2 _p2vs_location9;
layout(location = 10) in float _p2vs_location10;
layout(location = 11) in float _p2vs_location11;
layout(location = 12) in float _p2vs_location12;
layout(location = 13) in vec2 _p2vs_location13;
layout(location = 14) in vec4 _p2vs_location14;
layout(location = 15) in vec4 _p2vs_location15;
smooth out vec4 _vs2fs_location0;
smooth out vec4 _vs2fs_location1;
smooth out vec4 _vs2fs_location2;
smooth out vec4 _vs2fs_location3;
smooth out vec4 _vs2fs_location4;
smooth out vec4 _vs2fs_location5;
smooth out vec4 _vs2fs_location6;
smooth out vec4 _vs2fs_location7;

void main() {
    VsIn in_ = VsIn(_p2vs_location0, _p2vs_location1, _p2vs_location2, _p2vs_location3, _p2vs_location4, _p2vs_location5, _p2vs_location6, _p2vs_location7, _p2vs_location8, _p2vs_location9, _p2vs_location10, _p2vs_location11, _p2vs_location12, _p2vs_location13, _p2vs_location14, _p2vs_location15);
    VsOut out_ = VsOut(vec4(0.0), vec4(0.0), vec4(0.0), vec4(0.0), vec4(0.0), vec4(0.0), vec4(0.0), vec4(0.0), vec4(0.0));
    out_.localHalf = vec4(in_.local, in_.half_);
    out_.params = vec4(in_.radius, in_.style, in_.strokeW, in_.mode);
    out_.color = in_.color;
    out_.clipRect = vec4(in_.clipMin, in_.clipMax);
    out_.uvUnitAa = vec4(in_.uv, in_.texUnit, in_.aa);
    out_.clipRangeGradA = vec4(in_.clipRange, in_.gradA.xy);
    out_.grad = vec4(in_.gradA.zw, in_.gradB.xy);
    float _e40 = _group_1_binding_0_vs.screenSize.y;
    out_.fragGradBz = vec4(in_.pos.x, (_e40 - in_.pos.y), in_.gradB.z, 0.0);
    vec2 _e51 = _group_1_binding_0_vs.screenSize;
    vec2 ndc = (in_.pos / _e51);
    out_.position = vec4(((ndc.x * 2.0) - 1.0), (1.0 - (ndc.y * 2.0)), 0.0, 1.0);
    VsOut _e67 = out_;
    gl_Position = _e67.position;
    _vs2fs_location0 = _e67.localHalf;
    _vs2fs_location1 = _e67.params;
    _vs2fs_location2 = _e67.color;
    _vs2fs_location3 = _e67.clipRect;
    _vs2fs_location4 = _e67.uvUnitAa;
    _vs2fs_location5 = _e67.clipRangeGradA;
    _vs2fs_location6 = _e67.grad;
    _vs2fs_location7 = _e67.fragGradBz;
    return;
}

