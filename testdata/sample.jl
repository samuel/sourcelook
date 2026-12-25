"Multiply a number by itself."
square(n::Int) = n^2

for i in 1:5
    println("Square of $i is $(square(i))")
end
