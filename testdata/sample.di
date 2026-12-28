// D import file for sample.d
module sample;

import std.range : isInputRange;

struct Point
{
    double x, y;
    double length() const pure nothrow @safe;
}

double total(R)(R points) if (isInputRange!R);
