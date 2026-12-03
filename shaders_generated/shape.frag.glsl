#version 330 core
struct Uniforms {
    vec2 screenSize;
    float clipEnabled;
    float _pad;
};
struct FsIn {
    vec2 local;
    vec4 color;
    float shapeType;
    vec2 clipMin;
    vec2 clipMax;
    vec2 fragPos;
};
layout(std140) uniform Uniforms_block_0Fragment { Uniforms _group_3_binding_0_fs; };

smooth in vec2 _vs2fs_location0;
smooth in vec4 _vs2fs_location1;
smooth in float _vs2fs_location2;
smooth in vec2 _vs2fs_location3;
smooth in vec2 _vs2fs_location4;
smooth in vec2 _vs2fs_location5;
layout(location = 0) out vec4 _fs2p_location0;

void main() {
    FsIn in_ = FsIn(_vs2fs_location0, _vs2fs_location1, _vs2fs_location2, _vs2fs_location3, _vs2fs_location4, _vs2fs_location5);
    bool local = false;
    bool local_1 = false;
    bool local_2 = false;
    bool local_3 = false;
    float edgeDist = 0.0;
    float _e3 = _group_3_binding_0_fs.clipEnabled;
    if ((_e3 > 0.5)) {
        if (!((in_.fragPos.x < in_.clipMin.x))) {
            local_1 = (in_.fragPos.x >= in_.clipMax.x);
        } else {
            local_1 = true;
        }
        bool _e22 = local_1;
        if (!(_e22)) {
            local_2 = (in_.fragPos.y < in_.clipMin.y);
        } else {
            local_2 = true;
        }
        bool _e32 = local_2;
        if (!(_e32)) {
            local_3 = (in_.fragPos.y >= in_.clipMax.y);
        } else {
            local_3 = true;
        }
        bool _e42 = local_3;
        local = _e42;
    } else {
        local = false;
    }
    bool _e44 = local;
    if (_e44) {
        discard;
    }
    edgeDist = (0.5 - max(abs(in_.local.x), abs(in_.local.y)));
    if ((in_.shapeType > 0.5)) {
        edgeDist = (0.5 - length(in_.local));
    }
    float _e62 = edgeDist;
    float _e63 = fwidth(_e62);
    float d = (_e63 * 1.5);
    float _e67 = edgeDist;
    float coverage = smoothstep(-(d), d, _e67);
    _fs2p_location0 = vec4(in_.color.xyz, (in_.color.w * coverage));
    return;
}

