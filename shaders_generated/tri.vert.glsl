#version 330 core
struct Uniforms {
    vec2 screenSize;
    float clipEnabled;
    float _pad;
};
struct VsIn {
    vec2 pos;
    vec3 bary;
    vec4 color;
    vec2 clipMin;
    vec2 clipMax;
};
struct VsOut {
    vec4 position;
    vec3 bary;
    vec4 color;
    vec2 clipMin;
    vec2 clipMax;
    vec2 fragPos;
};
layout(std140) uniform Uniforms_block_0Vertex { Uniforms _group_1_binding_0_vs; };

layout(location = 0) in vec2 _p2vs_location0;
layout(location = 1) in vec3 _p2vs_location1;
layout(location = 2) in vec4 _p2vs_location2;
layout(location = 3) in vec2 _p2vs_location3;
layout(location = 4) in vec2 _p2vs_location4;
smooth out vec3 _vs2fs_location0;
smooth out vec4 _vs2fs_location1;
smooth out vec2 _vs2fs_location2;
smooth out vec2 _vs2fs_location3;
smooth out vec2 _vs2fs_location4;

void main() {
    VsIn in_ = VsIn(_p2vs_location0, _p2vs_location1, _p2vs_location2, _p2vs_location3, _p2vs_location4);
    VsOut out_ = VsOut(vec4(0.0), vec3(0.0), vec4(0.0), vec2(0.0), vec2(0.0), vec2(0.0));
    float _e8 = _group_1_binding_0_vs.screenSize.y;
    out_.fragPos = vec2(in_.pos.x, (_e8 - in_.pos.y));
    vec2 _e16 = _group_1_binding_0_vs.screenSize;
    vec2 ndc = (in_.pos / _e16);
    out_.position = vec4(((ndc.x * 2.0) - 1.0), (1.0 - (ndc.y * 2.0)), 0.0, 1.0);
    out_.bary = in_.bary;
    out_.color = in_.color;
    out_.clipMin = in_.clipMin;
    out_.clipMax = in_.clipMax;
    VsOut _e40 = out_;
    gl_Position = _e40.position;
    _vs2fs_location0 = _e40.bary;
    _vs2fs_location1 = _e40.color;
    _vs2fs_location2 = _e40.clipMin;
    _vs2fs_location3 = _e40.clipMax;
    _vs2fs_location4 = _e40.fragPos;
    return;
}

