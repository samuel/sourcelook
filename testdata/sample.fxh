// Shared by the effects.
#define MAX_LIGHTS 4

struct Light
{
    float3 position;
    float intensity;
};

Light Lights[MAX_LIGHTS];
