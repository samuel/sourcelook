// Square each value in a buffer.
RWStructuredBuffer<float> Data : register(u0);

[numthreads(64, 1, 1)]
void main(uint3 id : SV_DispatchThreadID)
{
    float n = Data[id.x];
    Data[id.x] = n * n;
}
