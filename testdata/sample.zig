const std = @import("std");

/// Returns `n` multiplied by itself.
fn square(n: u32) u32 {
    return n * n;
}

pub fn main() void {
    for (1..6) |i| {
        std.debug.print("Square of {d} is {d}\n", .{ i, square(@intCast(i)) });
    }
}
