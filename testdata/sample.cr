# Returns *n* multiplied by itself.
def square(n : Int32) : Int32
  n * n
end

(1..5).each do |i|
  puts "Square of #{i} is #{square(i)}"
end
