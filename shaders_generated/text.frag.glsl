#version 330 core
struct Uniforms {
    vec2 screenSize;
    float clipEnabled;
    float _pad;
};
struct FsIn {
    vec2 uv;
    vec4 color;
    vec2 clipMin;
    vec2 clipMax;
    vec2 fragPos;
    vec4 position;
};
layout(std140) uniform Uniforms_block_0Fragment { Uniforms _group_3_binding_0_fs; };

uniform sampler2D _group_2_binding_0_fs;

smooth in vec2 _vs2fs_location0;
smooth in vec4 _vs2fs_location1;
smooth in vec2 _vs2fs_location2;
smooth in vec2 _vs2fs_location3;
smooth in vec2 _vs2fs_location4;
layout(location = 0) out vec4 _fs2p_location0;

void main() {
    FsIn in_ = FsIn(_vs2fs_location0, _vs2fs_location1, _vs2fs_location2, _vs2fs_location3, _vs2fs_location4, gl_FragCoord);
    bool local = false;
    bool local_1 = false;
    bool local_2 = false;
    bool local_3 = false;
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
    vec4 t = texture(_group_2_binding_0_fs, vec2(in_.uv));
    vec3 m = t.xyz;
    float a = ((((m.x + m.y) + m.z) / 3.0) * in_.color.w);
    _fs2p_location0 = vec4(((in_.color.xyz * m) * in_.color.w), a);
    return;
}

