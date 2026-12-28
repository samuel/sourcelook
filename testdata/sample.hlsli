#ifndef COMMON_HLSLI
#define COMMON_HLSLI

cbuffer Camera : register(b0)
{
    float4x4 viewProjection;
};

// Convert a color from sRGB to linear.
float3 ToLinear(float3 color)
{
    return pow(saturate(color), 2.2);
}

#endif
