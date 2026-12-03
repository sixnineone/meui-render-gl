#version 330 core
struct Uniforms {
    vec2 dir;
    vec2 pixelSize;
};
layout(std140) uniform Uniforms_block_0Fragment { Uniforms _group_3_binding_0_fs; };

uniform sampler2D _group_2_binding_0_fs;

smooth in vec2 _vs2fs_location0;
layout(location = 0) out vec4 _fs2p_location0;

void main() {
    vec2 uv = _vs2fs_location0;
    vec4 col = vec4(0.0);
    vec4 _e3 = texture(_group_2_binding_0_fs, vec2(uv));
    col = (_e3 * 0.271);
    vec2 _e9 = _group_3_binding_0_fs.dir;
    vec2 _e12 = _group_3_binding_0_fs.pixelSize;
    vec2 o1_ = (_e9 * _e12);
    vec2 o2_ = (o1_ * 2.0);
    vec2 o3_ = (o1_ * 3.0);
    vec4 _e18 = col;
    vec4 _e22 = texture(_group_2_binding_0_fs, vec2((uv + o1_)));
    col = (_e18 + (_e22 * 0.217));
    vec4 _e26 = col;
    vec4 _e30 = texture(_group_2_binding_0_fs, vec2((uv - o1_)));
    col = (_e26 + (_e30 * 0.217));
    vec4 _e34 = col;
    vec4 _e38 = texture(_group_2_binding_0_fs, vec2((uv + o2_)));
    col = (_e34 + (_e38 * 0.111));
    vec4 _e42 = col;
    vec4 _e46 = texture(_group_2_binding_0_fs, vec2((uv - o2_)));
    col = (_e42 + (_e46 * 0.111));
    vec4 _e50 = col;
    vec4 _e54 = texture(_group_2_binding_0_fs, vec2((uv + o3_)));
    col = (_e50 + (_e54 * 0.037));
    vec4 _e58 = col;
    vec4 _e62 = texture(_group_2_binding_0_fs, vec2((uv - o3_)));
    col = (_e58 + (_e62 * 0.037));
    vec4 _e66 = col;
    _fs2p_location0 = _e66;
    return;
}

