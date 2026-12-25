(* Multiply a number by itself. *)
let square n = n * n

let () =
  for i = 1 to 5 do
    Printf.printf "Square of %d is %d\n" i (square i)
  done
