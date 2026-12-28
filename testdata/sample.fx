float4x4 World;
texture Diffuse;
sampler2D DiffuseSampler = sampler_state { Texture = <Diffuse>; };

float4 PixelMain(float2 uv : TEXCOORD0) : COLOR0
{
    return tex2D(DiffuseSampler, uv); // no lighting
}

technique Simple
{
    pass P0
    {
        PixelShader = compile ps_3_0 PixelMain();
    }
}
