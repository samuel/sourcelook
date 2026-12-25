# Print the first squares.
square = fn n -> n * n end

Enum.each(1..5, fn i ->
  IO.puts("Square of #{i} is #{square.(i)}")
end)
