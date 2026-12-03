#version 330 core
struct Uniforms {
    vec4 color;
    vec4 color2_;
    uint blendMode;
    uint shapeType;
    uint gradientType;
    uint _pad;
};
layout(std140) uniform Uniforms_block_0Fragment { Uniforms _group_3_binding_0_fs; };

smooth in vec2 _vs2fs_location0;
layout(location = 0) out vec4 _fs2p_location0;

void main() {
    vec2 local = _vs2fs_location0;
    vec4 src = vec4(0.0);
    float t = 0.5;
    float edgeDist = 0.0;
    vec4 _e3 = _group_3_binding_0_fs.color;
    src = _e3;
    uint _e7 = _group_3_binding_0_fs.gradientType;
    if ((_e7 > 0u)) {
        uint _e14 = _group_3_binding_0_fs.gradientType;
        if ((_e14 == 1u)) {
            t = clamp((local.x + 0.5), 0.0, 1.0);
        } else {
            uint _e25 = _group_3_binding_0_fs.gradientType;
            if ((_e25 == 2u)) {
                t = clamp((local.y + 0.5), 0.0, 1.0);
            } else {
                uint _e36 = _group_3_binding_0_fs.gradientType;
                if ((_e36 == 3u)) {
                    t = clamp((length(local) * 1.414), 0.0, 1.0);
                }
            }
        }
        vec4 _e47 = _group_3_binding_0_fs.color;
        vec4 _e50 = _group_3_binding_0_fs.color2_;
        float _e51 = t;
        src = mix(_e47, _e50, _e51);
    }
    edgeDist = (0.5 - max(abs(local.x), abs(local.y)));
    uint _e63 = _group_3_binding_0_fs.shapeType;
    if ((_e63 == 1u)) {
        edgeDist = (0.5 - length(local));
    }
    float _e69 = edgeDist;
    float _e70 = fwidth(_e69);
    float d = (_e70 * 1.5);
    float _e74 = edgeDist;
    float coverage = smoothstep(-(d), d, _e74);
    vec4 _e76 = src;
    float _e79 = src.w;
    _fs2p_location0 = vec4(_e76.xyz, (_e79 * coverage));
    return;
}

