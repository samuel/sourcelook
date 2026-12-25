defmodule Sample do
  @doc "Multiplies a number by itself."
  def square(n), do: n * n

  def run do
    for i <- 1..5, do: IO.puts("Square of #{i} is #{square(i)}")
  end
end
