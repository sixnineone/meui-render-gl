#version 330 core
struct FsIn {
    vec4 localHalf;
    vec4 params;
    vec4 color;
};
smooth in vec4 _vs2fs_location0;
smooth in vec4 _vs2fs_location1;
smooth in vec4 _vs2fs_location2;
layout(location = 0) out vec4 _fs2p_location0;

void main() {
    FsIn in_ = FsIn(_vs2fs_location0, _vs2fs_location1, _vs2fs_location2);
    float alpha = 0.0;
    vec2 local = in_.localHalf.xy;
    vec2 half_ = in_.localHalf.zw;
    float radius = in_.params.x;
    float style = in_.params.y;
    float strokeW = in_.params.z;
    vec2 q = (abs(local) - (half_ - vec2(radius)));
    float d = ((length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0)) - radius);
    float _e26 = fwidth(d);
    float aa = max(_e26, 1e-05);
    if ((style < 0.5)) {
        alpha = clamp((0.5 - (d / aa)), 0.0, 1.0);
    } else {
        if ((style < 2.5)) {
            float sw = max(strokeW, 1.0);
            float outer = clamp((0.5 - (d / aa)), 0.0, 1.0);
            float inner = clamp((0.5 - ((d + sw) / aa)), 0.0, 1.0);
            alpha = (outer - inner);
        } else {
            alpha = clamp((0.5 + (d / aa)), 0.0, 1.0);
        }
    }
    float _e64 = alpha;
    float _e68 = alpha;
    _fs2p_location0 = vec4((in_.color.xyz * _e64), (in_.color.w * _e68));
    return;
}

