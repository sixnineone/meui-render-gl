#version 330 core
struct Uniforms {
    vec2 screenSize;
    float clipEnabled;
    float _pad;
    vec4 clipPlanes[24];
};
struct FsIn {
    vec4 localHalf;
    vec4 params;
    vec4 color;
    vec4 clipRect;
    vec4 uvUnitAa;
    vec4 clipRangeGradA;
    vec4 grad;
    vec4 fragGradBz;
};
layout(std140) uniform Uniforms_block_0Fragment { Uniforms _group_3_binding_0_fs; };

uniform sampler2D _group_2_binding_0_fs;

uniform sampler2D _group_2_binding_1_fs;

uniform sampler2D _group_2_binding_2_fs;

uniform sampler2D _group_2_binding_3_fs;

uniform sampler2D _group_2_binding_4_fs;

uniform sampler2D _group_2_binding_5_fs;

uniform sampler2D _group_2_binding_6_fs;

uniform sampler2D _group_2_binding_7_fs;

smooth in vec4 _vs2fs_location0;
smooth in vec4 _vs2fs_location1;
smooth in vec4 _vs2fs_location2;
smooth in vec4 _vs2fs_location3;
smooth in vec4 _vs2fs_location4;
smooth in vec4 _vs2fs_location5;
smooth in vec4 _vs2fs_location6;
smooth in vec4 _vs2fs_location7;
layout(location = 0) out vec4 _fs2p_location0;

vec4 sampleUnit(float unit, vec2 uv) {
    uint u_1 = uint((unit + 0.5));
    if ((u_1 == 0u)) {
        vec4 _e10 = textureLod(_group_2_binding_0_fs, vec2(uv), 0.0);
        return _e10;
    }
    if ((u_1 == 1u)) {
        vec4 _e16 = textureLod(_group_2_binding_1_fs, vec2(uv), 0.0);
        return _e16;
    }
    if ((u_1 == 2u)) {
        vec4 _e22 = textureLod(_group_2_binding_2_fs, vec2(uv), 0.0);
        return _e22;
    }
    if ((u_1 == 3u)) {
        vec4 _e28 = textureLod(_group_2_binding_3_fs, vec2(uv), 0.0);
        return _e28;
    }
    if ((u_1 == 4u)) {
        vec4 _e34 = textureLod(_group_2_binding_4_fs, vec2(uv), 0.0);
        return _e34;
    }
    if ((u_1 == 5u)) {
        vec4 _e40 = textureLod(_group_2_binding_5_fs, vec2(uv), 0.0);
        return _e40;
    }
    if ((u_1 == 6u)) {
        vec4 _e46 = textureLod(_group_2_binding_6_fs, vec2(uv), 0.0);
        return _e46;
    }
    vec4 _e50 = textureLod(_group_2_binding_7_fs, vec2(uv), 0.0);
    return _e50;
}

float gradientT(vec2 fragPos, vec4 gradA, vec4 gradB) {
    float kind = gradA.x;
    if ((kind < 1.5)) {
        vec2 d = (gradB.xy - gradA.yz);
        float dd = dot(d, d);
        if ((dd < 1e-06)) {
            return 0.0;
        }
        return (dot((fragPos - gradA.yz), d) / dd);
    }
    if ((kind < 2.5)) {
        return (length((fragPos - gradA.yz)) / max(gradA.w, 1e-06));
    }
    vec2 d_1 = (fragPos - gradA.yz);
    float a_1 = (atan(d_1.y, d_1.x) - radians(gradA.w));
    float t = (a_1 / 6.2831855);
    return (t - floor(t));
}

vec4 baseColor(vec2 fragPos_1, vec4 gradA_1, vec4 gradB_1, float texUnit, float mode, vec4 color) {
    vec3 rgb = vec3(0.0);
    float a = 0.0;
    bool local_3 = false;
    bool local_4 = false;
    bool local_5 = false;
    rgb = color.xyz;
    a = color.w;
    if ((gradA_1.x > 0.5)) {
        if (!((mode < 0.5))) {
            if ((mode > 2.5)) {
                local_5 = (mode < 3.5);
            } else {
                local_5 = false;
            }
            bool _e27 = local_5;
            local_4 = _e27;
        } else {
            local_4 = true;
        }
        bool _e29 = local_4;
        local_3 = _e29;
    } else {
        local_3 = false;
    }
    bool _e31 = local_3;
    if (_e31) {
        float _e32 = gradientT(fragPos_1, gradA_1, gradB_1);
        vec4 _e38 = sampleUnit(texUnit, vec2(clamp(_e32, 0.0, 1.0), gradB_1.z));
        rgb = _e38.xyz;
        a = (_e38.w * color.w);
    }
    vec3 _e43 = rgb;
    float _e44 = a;
    return vec4(_e43, _e44);
}

void main() {
    FsIn in_ = FsIn(_vs2fs_location0, _vs2fs_location1, _vs2fs_location2, _vs2fs_location3, _vs2fs_location4, _vs2fs_location5, _vs2fs_location6, _vs2fs_location7);
    bool local = false;
    bool local_1 = false;
    bool local_2 = false;
    uint i = 0u;
    vec3 ac = vec3(0.0);
    float alpha = 0.0;
    vec2 fragPos_2 = in_.fragGradBz.xy;
    vec4 gradA_2 = vec4(in_.clipRangeGradA.zw, in_.grad.xy);
    vec4 gradB_2 = vec4(in_.grad.zw, in_.fragGradBz.z, 0.0);
    float mode_1 = in_.params.w;
    vec2 clipMin = in_.clipRect.xy;
    vec2 clipMax = in_.clipRect.zw;
    float _e22 = _group_3_binding_0_fs.clipEnabled;
    if ((_e22 > 0.5)) {
        if (!((fragPos_2.x < clipMin.x))) {
            local = (fragPos_2.x >= clipMax.x);
        } else {
            local = true;
        }
        bool _e35 = local;
        if (!(_e35)) {
            local_1 = (fragPos_2.y < clipMin.y);
        } else {
            local_1 = true;
        }
        bool _e43 = local_1;
        if (!(_e43)) {
            local_2 = (fragPos_2.y >= clipMax.y);
        } else {
            local_2 = true;
        }
        bool _e51 = local_2;
        if (_e51) {
            discard;
        }
        uint base = uint((in_.clipRangeGradA.x + 0.5));
        uint count = uint((in_.clipRangeGradA.y + 0.5));
        bool loop_init = true;
        while(true) {
            if (!loop_init) {
                uint _e81 = i;
                i = (_e81 + 1u);
            }
            loop_init = false;
            uint _e64 = i;
            if ((_e64 < 24u)) {
            } else {
                break;
            }
            {
                uint _e67 = i;
                if ((_e67 >= count)) {
                    break;
                }
                uint _e71 = i;
                vec4 pl = _group_3_binding_0_fs.clipPlanes[min(uint((base + _e71)), 23u)];
                if (((dot(pl.xy, fragPos_2) + pl.z) < 0.0)) {
                    discard;
                }
            }
        }
    }
    if ((mode_1 > 0.5)) {
        if ((mode_1 < 1.5)) {
            vec4 _e92 = sampleUnit(in_.uvUnitAa.z, in_.uvUnitAa.xy);
            vec3 m = _e92.xyz;
            float a_2 = ((((m.x + m.y) + m.z) / 3.0) * in_.color.w);
            _fs2p_location0 = vec4(((in_.color.xyz * m) * in_.color.w), a_2);
            return;
        }
        if ((mode_1 < 2.5)) {
            vec4 _e117 = sampleUnit(in_.uvUnitAa.z, in_.uvUnitAa.xy);
            _fs2p_location0 = (_e117 * in_.color);
            return;
        }
        vec3 bary = vec3(in_.localHalf.xy, in_.localHalf.z);
        vec3 fw = fwidth(bary);
        vec3 px = (bary / max(fw, vec3(1e-06)));
        ac = step(vec3(0.0), bary);
        if ((in_.uvUnitAa.w > 0.5)) {
            ac = clamp((px + vec3(0.5)), vec3(0.0), vec3(1.0));
        }
        vec4 _e149 = baseColor(fragPos_2, gradA_2, gradB_2, in_.uvUnitAa.z, mode_1, in_.color);
        float _e151 = ac.x;
        float _e153 = ac.y;
        float _e156 = ac.z;
        float ta = (min(min(_e151, _e153), _e156) * _e149.w);
        _fs2p_location0 = vec4((_e149.xyz * ta), ta);
        return;
    }
    vec2 local_6 = in_.localHalf.xy;
    vec2 half_ = in_.localHalf.zw;
    float radius = in_.params.x;
    float style = in_.params.y;
    float strokeW = in_.params.z;
    vec2 q = (abs(local_6) - (half_ - vec2(radius)));
    float d_2 = ((length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0)) - radius);
    float _e188 = fwidth(d_2);
    float aa = ((in_.uvUnitAa.w > 0.5) ? max(_e188, 1e-05) : 1e-05);
    if ((style < 0.5)) {
        alpha = clamp((0.5 - (d_2 / aa)), 0.0, 1.0);
    } else {
        if ((style < 1.5)) {
            float sw = max(strokeW, 1.0);
            float outer = clamp((0.5 - (d_2 / aa)), 0.0, 1.0);
            float inner = clamp((0.5 - ((d_2 + sw) / aa)), 0.0, 1.0);
            alpha = (outer - inner);
        } else {
            if ((style < 2.5)) {
                float sw_1 = max(strokeW, 1.0);
                float outer_1 = clamp((0.5 - (d_2 / aa)), 0.0, 1.0);
                float inner_1 = clamp((0.5 - ((d_2 + sw_1) / aa)), 0.0, 1.0);
                alpha = max((outer_1 - inner_1), inner_1);
            } else {
                alpha = clamp((0.5 + (d_2 / aa)), 0.0, 1.0);
            }
        }
    }
    vec4 _e252 = baseColor(fragPos_2, gradA_2, gradB_2, in_.uvUnitAa.z, mode_1, in_.color);
    float _e254 = alpha;
    float a_3 = (_e252.w * _e254);
    _fs2p_location0 = vec4((_e252.xyz * a_3), a_3);
    return;
}

