using System;
using System.Linq;

namespace Sample;

/// <summary>A point in two dimensions.</summary>
public record Point(double X, double Y)
{
    public double Length => Math.Sqrt(X * X + Y * Y);
}

public static class Program
{
    public static void Main(string[] args)
    {
        var points = new[] { new Point(3, 4), new Point(1, 1) };
        // Show the longest one.
        Console.WriteLine($"Longest: {points.Max(p => p.Length):F2}");
    }
}
