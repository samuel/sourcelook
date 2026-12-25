## Print the first squares.
proc square(n: int): int =
  n * n

for i in 1 .. 5:
  echo "Square of ", i, " is ", square(i)
