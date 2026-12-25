import std.stdio;

/// Returns n multiplied by itself.
int square(int n) pure nothrow
{
    return n * n;
}

void main()
{
    foreach (i; 1 .. 6)
        writefln("Square of %d is %d", i, square(i));
}
