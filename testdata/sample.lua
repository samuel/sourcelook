-- Multiply a number by itself.
local function square(n)
  return n * n
end

for i = 1, 5 do
  print(("Square of %d is %d"):format(i, square(i)))
end
